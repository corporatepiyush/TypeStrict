// WebKit JetStream 3.0 / SunSpider: date-format-tofte
// PHP-style calendar date formatting engine (Gregorian decomposition, leap years,
// day-of-year, ISO week, Swatch beats, ordinal suffixes, RFC 822, backslash escapes).

type DateParts = {
  readonly epochMs: Int;
  readonly year: Int;
  readonly month: Int;   // 0..11
  readonly day: Int;     // 1..31
  readonly weekday: Int; // 0=Sun..6=Sat
  readonly hour: Int;    // 0..23
  readonly minute: Int;  // 0..59
  readonly second: Int;  // 0..59
};

const daysLong = list("Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday");
const daysShort = list("Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat");
const monthsShort = list("Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec");
const monthsLong = list(
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
);
const daysSuffix = list(
  "st", "nd", "rd", "th", "th", "th", "th",
  "th", "th", "th", "th", "th", "th", "th",
  "th", "th", "th", "th", "th", "th", "st",
  "nd", "rd", "th", "th", "th", "th", "th",
  "th", "th", "st",
);
const monthDays = list(31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31);
const cumMonthDays = list(0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334);

const isLeap = (y: Int): boolean => (y % 4 === 0 && y % 100 !== 0) || y % 400 === 0;

const floorDiv7 = (n: Int): Int => n >= 0 ? n / 7 : (n - 6) / 7;

const pad2 = (n: Int): string => n < 10 ? `0${n.show()}` : n.show();

const pad3 = (n: Int): string => n < 10 ? `00${n.show()}` : n < 100 ? `0${n.show()}` : n.show();

const decomposeUtc = (epochMs: Int): DateParts => {
  const totalSec = epochMs / 1000;
  const secOfDay = totalSec % 86400;
  const days = totalSec / 86400;
  const z = days + 719468;
  const era = z / 146097;
  const doe = z - era * 146097;
  const yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
  const y0 = yoe + era * 400;
  const doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
  const mp = (5 * doy + 2) / 153;
  const day = doy - (153 * mp + 2) / 5 + 1;
  const m1 = mp < 10 ? mp + 3 : mp - 9;
  const year = m1 <= 2 ? y0 + 1 : y0;
  return {
    epochMs: epochMs,
    year: year,
    month: m1 - 1,
    day: day,
    weekday: (days + 4) % 7,
    hour: secOfDay / 3600,
    minute: (secOfDay % 3600) / 60,
    second: secOfDay % 60,
  };
};

const dayOfYear = (d: DateParts): Int =>
  cumMonthDays.at(d.month) + (d.month >= 2 && isLeap(d.year) ? 1 : 0) + (d.day - 1);

const daysInMonth = (d: DateParts): Int =>
  d.month === 1 && isLeap(d.year) ? 29 : monthDays.at(d.month);

const isoWeekOf = (year: Int, doy: Int, weekday: Int): Int => {
  const leap = isLeap(year) ? 1 : 0;
  const beforeNY = 364 + leap - doy;
  const isoWd = weekday !== 0 ? weekday - 1 : 6;
  const nyWd = (weekday - (doy % 7) + 7) % 7;
  const nyDay = nyWd !== 0 ? nyWd - 1 : 6;
  const prevYear = year - 1;
  const prevDoy = isLeap(prevYear) ? 365 : 364;
  const prevDec31Wd = (nyWd + 6) % 7;
  return beforeNY <= 2 && isoWd <= 2 - beforeNY ? 1
    : doy <= 2 && nyDay >= 4 && doy >= 6 - nyDay ? isoWeekOf(prevYear, prevDoy, prevDec31Wd)
    : nyDay <= 3 ? 1 + floorDiv7(doy + nyDay)
    : 1 + floorDiv7(doy - (7 - nyDay));
};

const swatchBeats = (d: DateParts): string => {
  // UTC timezoneOffset = 0, so off = (0 + 60) * 60 = 3600
  const secs = d.hour * 3600 + d.minute * 60 + d.second + 3600;
  const raw = (secs.toFloat() / 86.4).floor().toInt().orElse(0);
  const b1 = raw > 1000 ? raw - 1000 : raw;
  const b2 = b1 < 0 ? b1 + 1000 : b1;
  return pad3(b2);
};

const rfc822 = (d: DateParts): string =>
  `${daysShort.at(d.weekday)}, ${d.day.show()} ${monthsShort.at(d.month)} ${d.year.show()} ${pad2(d.hour)}:${pad2(d.minute)}:${pad2(d.second)} -0000`;

const formatChar = (d: DateParts, c: Int): string =>
  c === 97 ? (d.hour > 11 ? "pm" : "am")                                // a
  : c === 65 ? (d.hour > 11 ? "PM" : "AM")                              // A
  : c === 66 ? swatchBeats(d)                                           // B
  : c === 100 ? pad2(d.day)                                             // d
  : c === 68 ? daysShort.at(d.weekday)                                  // D
  : c === 70 ? monthsLong.at(d.month)                                   // F
  : c === 103 ? (d.hour > 12 ? d.hour - 12 : d.hour).show()             // g (Tofte semantics)
  : c === 71 ? d.hour.show()                                            // G
  : c === 104 ? pad2(d.hour > 12 ? d.hour - 12 : d.hour)                // h (Tofte semantics)
  : c === 72 ? pad2(d.hour)                                             // H
  : c === 105 ? pad2(d.minute)                                          // i
  : c === 106 ? d.day.show()                                            // j
  : c === 108 ? daysLong.at(d.weekday)                                  // l
  : c === 76 ? (isLeap(d.year) ? "1" : "0")                             // L
  : c === 109 ? pad2(d.month + 1)                                       // m
  : c === 77 ? monthsShort.at(d.month)                                  // M
  : c === 110 ? (d.month + 1).show()                                    // n
  : c === 79 ? "-0000"                                                  // O (UTC)
  : c === 114 ? rfc822(d)                                               // r
  : c === 83 ? daysSuffix.at(d.day - 1)                                 // S
  : c === 115 ? pad2(d.second)                                          // s
  : c === 116 ? daysInMonth(d).show()                                   // t
  : c === 85 ? ((d.epochMs + 500) / 1000).show()                        // U
  : c === 87 ? isoWeekOf(d.year, dayOfYear(d), d.weekday).show()        // W
  : c === 119 ? d.weekday.show()                                        // w
  : c === 89 ? d.year.show()                                            // Y
  : c === 121 ? pad2(d.year % 100)                                      // y
  : c === 122 ? dayOfYear(d).show()                                     // z
  : byteOf(c.toByteWrapping()).text().orElse("");

const formatLoop = (d: DateParts, fmt: Bytes, i: Int, out: List<string>): string => {
  const c = fmt.at(i).orElse(0);
  return i >= fmt.length() ? join(out, "")
    : c === 92 && i + 1 < fmt.length()
      ? formatLoop(d, fmt, i + 2, out.append(fmt.slice(i + 1, i + 2).text().orElse("")))
    : formatLoop(d, fmt, i + 1, out.append(formatChar(d, c)));
};

const formatDate = (d: DateParts, fmt: Bytes): string => formatLoop(d, fmt, 0, list<string>());

const hashBytes = (b: Bytes, i: Int, h: Int): Int =>
  i >= b.length() ? h : hashBytes(b, i + 1, (h * 31 + b.at(i).orElse(0)).and(2147483647));

const fmtShort = utf8("Y-m-d");
const fmtLong = utf8("l, F d, Y g:i:s A");
const fmtFull = utf8("D, jS M Y H:i:s (\\z=z, \\W=W, \\L=L, \\t=t, @B) | r | y/n/j h:i:s a U w G O");

type RunRes = { readonly hash: Int; readonly chars: Int; readonly sample: string };

const stepBody = (i: Int, limit: Int, ms: Int, h: Int, chars: Int, sample: string): RunRes => {
  const d = decomposeUtc(ms);
  const s1 = formatDate(d, fmtShort);
  const s2 = formatDate(d, fmtLong);
  const s3 = formatDate(d, fmtFull);
  const b1 = utf8(s1);
  const b2 = utf8(s2);
  const b3 = utf8(s3);
  const h1 = h.xor(b1.at(6).orElse(0).or(b1.at(8).orElse(0).shiftLeft(8)))
    .xor(b2.at(10).orElse(0).shiftLeft(16).or(b2.at(11).orElse(0).shiftLeft(24)))
    .and(2147483647);
  const h2 = hashBytes(b3, 0, h1);
  const nextSample = i === limit - 1 ? `${s1} | ${s2} | ${s3}` : sample;
  return stepLoop(i + 1, limit, ms + 84266956, h2, chars + s1.length() + s2.length() + s3.length(), nextSample);
};

const stepLoop = (i: Int, limit: Int, ms: Int, h: Int, chars: Int, sample: string): RunRes =>
  i >= limit ? { hash: h, chars: chars, sample: sample } : stepBody(i, limit, ms, h, chars, sample);

// Start: 2007-01-01T01:11:11Z = 1167613871000 ms
const roundsStep = (r: Int, totalHash: Int, totalChars: Int): string => {
  const res = stepLoop(0, 4000, 1167613871000 + r * 3600000, 439041101, 0, "");
  return rounds(r - 1, totalHash.xor(res.hash).and(2147483647), totalChars + res.chars, res.sample);
};

const rounds = (r: Int, totalHash: Int, totalChars: Int, lastSample: string): string =>
  r <= 0
    ? `hash=${totalHash.show()} chars=${totalChars.show()}\n${lastSample}`
    : roundsStep(r, totalHash, totalChars);

export const main: Main = rounds(8, 439041101, 0, "");
