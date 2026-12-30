package rt

import (
	"math"
	"time"
	_ "time/tzdata" // zones work wherever the program runs
)

// Instant is a point on the timeline, without a zone: what logs and expiry times need.
type Instant struct{ t time.Time }

// Duration is a length of time, kept apart from instants so they cannot be mixed up.
type Duration struct{ d time.Duration }

// Zone is a named place's rules for local time.
type Zone struct{ l *time.Location }

// DateTime is an instant as a calendar and clock show it in a zone.
type DateTime struct{ t time.Time }

// CivilDate is a day on the calendar with no time: birthdays, due dates.
type CivilDate struct{ t time.Time } // midnight UTC, where every day has 24 hours

var Utc = Zone{time.UTC}

// instant converts to UTC BEFORE validating years 0..9999 so timezone offsets cannot
// sneak year -1 or 10000 past the four-digit RFC 3339 invariant (`RT10`).
func instant(t time.Time) Instant {
	t = t.Round(0).UTC()
	if y := t.Year(); y < 0 || y > 9999 {
		Trap("a time outside the years 0 to 9999")
	}
	return Instant{t}
}

// units scales a count to a duration, stopping instead of overflowing.
func units(count Int, unit time.Duration) Duration {
	if int64(count) > math.MaxInt64/int64(unit) || int64(count) < math.MinInt64/int64(unit) {
		Trap("a duration too long to hold")
	}
	return Duration{time.Duration(count) * unit}
}

// Constructors of durations by unit, so a bare number is never read in the wrong one.
func MillisOf(n Int) Duration  { return units(n, time.Millisecond) }
func SecondsOf(n Int) Duration { return units(n, time.Second) }
func MinutesOf(n Int) Duration { return units(n, time.Minute) }
func HoursOf(n Int) Duration   { return units(n, time.Hour) }

// Arithmetic, comparison and printing of durations.
func (d Duration) Plus(o Duration) Duration {
	return Duration{time.Duration(Int(d.d).Add(Int(o.d)))}
}
func (d Duration) Minus(o Duration) Duration {
	return Duration{time.Duration(Int(d.d).Sub(Int(o.d)))}
}
func (d Duration) Times(n Int) Duration         { return Duration{time.Duration(Int(d.d).Mul(n))} }
func (d Duration) IsLongerThan(o Duration) bool { return d.d > o.d }
func (d Duration) Millis() Int                  { return Int(d.d / time.Millisecond) }
func (d Duration) Seconds() Int                 { return Int(d.d / time.Second) }
func (d Duration) Show() string                 { return d.d.String() }

// Instant arithmetic and conversions: the difference of two instants is a duration.
func (i Instant) Plus(d Duration) Instant { return instant(i.t.Add(d.d)) }
func (i Instant) Minus(d Duration) Instant {
	if d.d == math.MinInt64 {
		Trap("a time outside the years 0 to 9999")
	}
	return instant(i.t.Add(-d.d))
}
func (i Instant) Since(o Instant) Duration {
	diff := i.t.Sub(o.t)
	if (diff == math.MaxInt64 || diff == math.MinInt64) && !o.t.Add(diff).Equal(i.t) {
		Trap("a duration too long to hold")
	}
	return Duration{diff}
}
func (i Instant) IsBefore(o Instant) bool { return i.t.Before(o.t) }
func (i Instant) Equals(o Instant) bool   { return i.t.Equal(o.t) }
func (i Instant) EpochMillis() Int        { return Int(i.t.UnixMilli()) }
func (i Instant) Iso() string             { return i.t.Format(time.RFC3339Nano) }
func (i Instant) At(z Zone) DateTime      { return DateTime{i.t.In(z.location())} }

// InstantAt reads milliseconds since 1970, the usual form in data.
func InstantAt(millis Int) Instant { return instant(time.UnixMilli(int64(millis))) }

// ParseInstant reads an RFC 3339 timestamp from outside input.
func ParseInstant(text string) Option[Instant] {
	t, err := time.Parse(time.RFC3339Nano, text)
	if err != nil || t.UTC().Year() < 0 || t.UTC().Year() > 9999 {
		return None[Instant]()
	}
	return Some(instant(t))
}

// CurrentTime is the clock as an effect, so pure code cannot read it.
func CurrentTime() IO[Instant] {
	return func(env Env) (Instant, any) { return instant(time.Now()), nil }
}

// location treats the zero zone as UTC.
func (z Zone) location() *time.Location {
	if z.l == nil {
		return time.UTC
	}
	return z.l
}

// Name is the zone's name.
func (z Zone) Name() string { return z.location().String() }

// ZoneNamed finds a place by its name.
func ZoneNamed(name string) Option[Zone] {
	if name == "" || name == "Local" { // a program means a place, not this machine
		return None[Zone]()
	}
	l, err := time.LoadLocation(name)
	if err != nil {
		return None[Zone]()
	}
	return Some(Zone{l})
}

var weekdays = [...]string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}

// Calendar and clock parts of a date and time in its zone.
func (d DateTime) Year() Int          { return Int(d.t.Year()) }
func (d DateTime) Month() Int         { return Int(d.t.Month()) }
func (d DateTime) Day() Int           { return Int(d.t.Day()) }
func (d DateTime) Hour() Int          { return Int(d.t.Hour()) }
func (d DateTime) Minute() Int        { return Int(d.t.Minute()) }
func (d DateTime) Second() Int        { return Int(d.t.Second()) }
func (d DateTime) Weekday() string    { return weekdays[d.t.Weekday()] }
func (d DateTime) Clock() string      { return d.t.Format(time.TimeOnly) }
func (d DateTime) Iso() string        { return d.t.Format(time.RFC3339Nano) }
func (d DateTime) Instant() Instant   { return instant(d.t) }
func (d DateTime) OffsetMinutes() Int { _, s := d.t.Zone(); return Int(s / 60) }
func (d DateTime) Date() CivilDate {
	y, m, day := d.t.Date()
	return civil(time.Date(y, m, day, 0, 0, 0, 0, time.UTC))
}

// civil refuses years that cannot be written in four digits.
func civil(t time.Time) CivilDate {
	if y := t.Year(); y < 0 || y > 9999 {
		Trap("a date outside the years 0 to 9999")
	}
	return CivilDate{t}
}

// DateOf gives none for days that do not exist, such as 30 February.
func DateOf(y, m, d Int) Option[CivilDate] {
	if y < 0 || y > 9999 || m < 1 || m > 12 || d < 1 || d > 31 {
		return None[CivilDate]()
	}
	t := time.Date(int(y), time.Month(m), int(d), 0, 0, 0, 0, time.UTC)
	if t.Day() != int(d) {
		return None[CivilDate]()
	}
	return Some(CivilDate{t})
}

// ParseDate reads `YYYY-MM-DD`.
func ParseDate(text string) Option[CivilDate] {
	t, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return None[CivilDate]()
	}
	return Some(CivilDate{t})
}

// Today is the date in a zone, as an effect.
func Today(z Zone) IO[CivilDate] {
	return func(env Env) (CivilDate, any) { return DateTime{time.Now().In(z.location())}.Date(), nil }
}

// Calendar parts of a date.
func (c CivilDate) Year() Int       { return Int(c.t.Year()) }
func (c CivilDate) Month() Int      { return Int(c.t.Month()) }
func (c CivilDate) Day() Int        { return Int(c.t.Day()) }
func (c CivilDate) Weekday() string { return weekdays[c.t.Weekday()] }
func (c CivilDate) Iso() string     { return c.t.Format(time.DateOnly) }

// PlusDays moves a date by days.
func (c CivilDate) PlusDays(n Int) CivilDate {
	if n > 4_000_000 || n < -4_000_000 {
		Trap("a date outside the years 0 to 9999")
	}
	return civil(c.t.AddDate(0, 0, int(n)))
}

// PlusMonths moves by months, as billing dates do.
func (c CivilDate) PlusMonths(n Int) CivilDate {
	if n > 120_000 || n < -120_000 {
		Trap("a date outside the years 0 to 9999")
	}
	y, m, d := c.t.Date()
	first := time.Date(y, m+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return civil(first.AddDate(0, 0, min(d, last)-1))
}

// Differences and comparisons of dates.
func (c CivilDate) DaysUntil(o CivilDate) Int { return Int((o.t.Unix() - c.t.Unix()) / 86400) }
func (c CivilDate) IsBefore(o CivilDate) bool { return c.t.Before(o.t) }
func (c CivilDate) Equals(o CivilDate) bool   { return c.t.Equal(o.t) }

// StartIn is the instant a date begins in a zone.
func (c CivilDate) StartIn(z Zone) Instant {
	y, m, d := c.t.Date()
	return instant(time.Date(y, m, d, 0, 0, 0, 0, z.location()))
}
