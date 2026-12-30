package main

import (
	"fmt"
	"math"
	"strconv"
)

type dateParts struct {
	epochMs int64
	year    int
	month   int // 0..11
	day     int // 1..31
	weekday int // 0=Sun..6=Sat
	hour    int // 0..23
	minute  int // 0..59
	second  int // 0..59
}

var daysLong = [7]string{
	"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
}
var daysShort = [7]string{
	"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat",
}
var monthsShort = [12]string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}
var monthsLong = [12]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}
var daysSuffix = [31]string{
	"st", "nd", "rd", "th", "th", "th", "th",
	"th", "th", "th", "th", "th", "th", "th",
	"th", "th", "th", "th", "th", "th", "st",
	"nd", "rd", "th", "th", "th", "th", "th",
	"th", "th", "st",
}
var monthDays = [12]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
var cumMonthDays = [12]int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}

func isLeap(y int) bool {
	return (y%4 == 0 && y%100 != 0) || y%400 == 0
}

func floorDiv7(n int) int {
	if n >= 0 {
		return n / 7
	}
	return (n - 6) / 7
}

func appendInt(dst []byte, n int) []byte {
	if n >= 0 {
		if n < 10 {
			return append(dst, byte('0'+n))
		}
		if n < 100 {
			return append(dst, byte('0'+n/10), byte('0'+n%10))
		}
		if n < 1000 {
			return append(dst, byte('0'+n/100), byte('0'+(n/10)%10), byte('0'+n%10))
		}
		if n < 10000 {
			return append(dst, byte('0'+n/1000), byte('0'+(n/100)%10), byte('0'+(n/10)%10), byte('0'+n%10))
		}
	}
	return strconv.AppendInt(dst, int64(n), 10)
}

func appendPad2(dst []byte, n int) []byte {
	if n >= 0 && n < 100 {
		return append(dst, byte('0'+n/10), byte('0'+n%10))
	}
	if n < 10 {
		dst = append(dst, '0')
	}
	return strconv.AppendInt(dst, int64(n), 10)
}

func appendPad3(dst []byte, n int) []byte {
	if n >= 0 && n < 1000 {
		return append(dst, byte('0'+n/100), byte('0'+(n/10)%10), byte('0'+n%10))
	}
	return strconv.AppendInt(dst, int64(n), 10)
}

func decomposeUtc(epochMs int64) dateParts {
	totalSec := epochMs / 1000
	secOfDay := int(totalSec % 86400)
	days := int(totalSec / 86400)
	z := days + 719468
	era := z / 146097
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	y0 := yoe + era*400
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	day := doy - (153*mp+2)/5 + 1
	var m1 int
	if mp < 10 {
		m1 = mp + 3
	} else {
		m1 = mp - 9
	}
	year := y0
	if m1 <= 2 {
		year = y0 + 1
	}
	return dateParts{
		epochMs: epochMs,
		year:    year,
		month:   m1 - 1,
		day:     day,
		weekday: (days + 4) % 7,
		hour:    secOfDay / 3600,
		minute:  (secOfDay % 3600) / 60,
		second:  secOfDay % 60,
	}
}

func dayOfYear(d dateParts) int {
	leapAdd := 0
	if d.month >= 2 && isLeap(d.year) {
		leapAdd = 1
	}
	return cumMonthDays[d.month] + leapAdd + (d.day - 1)
}

func daysInMonth(d dateParts) int {
	if d.month == 1 && isLeap(d.year) {
		return 29
	}
	return monthDays[d.month]
}

func isoWeekOf(year, doy, weekday int) int {
	leap := 0
	if isLeap(year) {
		leap = 1
	}
	beforeNY := 364 + leap - doy
	isoWd := 6
	if weekday != 0 {
		isoWd = weekday - 1
	}
	nyWd := (weekday - (doy % 7) + 7) % 7
	nyDay := 6
	if nyWd != 0 {
		nyDay = nyWd - 1
	}
	if beforeNY <= 2 && isoWd <= 2-beforeNY {
		return 1
	}
	if doy <= 2 && nyDay >= 4 && doy >= 6-nyDay {
		prevYear := year - 1
		prevDoy := 364
		if isLeap(prevYear) {
			prevDoy = 365
		}
		prevDec31Wd := (nyWd + 6) % 7
		return isoWeekOf(prevYear, prevDoy, prevDec31Wd)
	}
	if nyDay <= 3 {
		return 1 + floorDiv7(doy+nyDay)
	}
	return 1 + floorDiv7(doy-(7-nyDay))
}

func appendSwatchBeats(dst []byte, d dateParts) []byte {
	secs := d.hour*3600 + d.minute*60 + d.second + 3600
	b := int(math.Floor(float64(secs) / 86.4))
	if b > 1000 {
		b -= 1000
	}
	if b < 0 {
		b += 1000
	}
	return appendPad3(dst, b)
}

func appendRFC822(dst []byte, d dateParts) []byte {
	dst = append(dst, daysShort[d.weekday]...)
	dst = append(dst, ", "...)
	dst = appendInt(dst, d.day)
	dst = append(dst, ' ')
	dst = append(dst, monthsShort[d.month]...)
	dst = append(dst, ' ')
	dst = appendInt(dst, d.year)
	dst = append(dst, ' ')
	dst = appendPad2(dst, d.hour)
	dst = append(dst, ':')
	dst = appendPad2(dst, d.minute)
	dst = append(dst, ':')
	dst = appendPad2(dst, d.second)
	return append(dst, " -0000"...)
}

func formatDate(dst []byte, d dateParts, fmtStr string) []byte {
	dst = dst[:0]
	n := len(fmtStr)
	for i := 0; i < n; {
		c := fmtStr[i]
		if c == '\\' && i+1 < n {
			dst = append(dst, fmtStr[i+1])
			i += 2
			continue
		}
		switch c {
		case 'a':
			if d.hour > 11 {
				dst = append(dst, "pm"...)
			} else {
				dst = append(dst, "am"...)
			}
		case 'A':
			if d.hour > 11 {
				dst = append(dst, "PM"...)
			} else {
				dst = append(dst, "AM"...)
			}
		case 'B':
			dst = appendSwatchBeats(dst, d)
		case 'd':
			dst = appendPad2(dst, d.day)
		case 'D':
			dst = append(dst, daysShort[d.weekday]...)
		case 'F':
			dst = append(dst, monthsLong[d.month]...)
		case 'g':
			h := d.hour
			if h > 12 {
				h -= 12
			}
			dst = appendInt(dst, h)
		case 'G':
			dst = appendInt(dst, d.hour)
		case 'h':
			h := d.hour
			if h > 12 {
				h -= 12
			}
			dst = appendPad2(dst, h)
		case 'H':
			dst = appendPad2(dst, d.hour)
		case 'i':
			dst = appendPad2(dst, d.minute)
		case 'j':
			dst = appendInt(dst, d.day)
		case 'l':
			dst = append(dst, daysLong[d.weekday]...)
		case 'L':
			if isLeap(d.year) {
				dst = append(dst, '1')
			} else {
				dst = append(dst, '0')
			}
		case 'm':
			dst = appendPad2(dst, d.month+1)
		case 'M':
			dst = append(dst, monthsShort[d.month]...)
		case 'n':
			dst = appendInt(dst, d.month+1)
		case 'O':
			dst = append(dst, "-0000"...)
		case 'r':
			dst = appendRFC822(dst, d)
		case 'S':
			dst = append(dst, daysSuffix[d.day-1]...)
		case 's':
			dst = appendPad2(dst, d.second)
		case 't':
			dst = appendInt(dst, daysInMonth(d))
		case 'U':
			dst = strconv.AppendInt(dst, (d.epochMs+500)/1000, 10)
		case 'W':
			dst = appendInt(dst, isoWeekOf(d.year, dayOfYear(d), d.weekday))
		case 'w':
			dst = appendInt(dst, d.weekday)
		case 'Y':
			dst = appendInt(dst, d.year)
		case 'y':
			dst = appendPad2(dst, d.year%100)
		case 'z':
			dst = appendInt(dst, dayOfYear(d))
		default:
			dst = append(dst, c)
		}
		i++
	}
	return dst
}

func hashBytes(b []byte, h int64) int64 {
	for _, c := range b {
		h = (h*31 + int64(c)) & 2147483647
	}
	return h
}

func byteAt(b []byte, idx int) int64 {
	if idx < len(b) {
		return int64(b[idx])
	}
	return 0
}

const (
	fmtShort = "Y-m-d"
	fmtLong  = "l, F d, Y g:i:s A"
	fmtFull  = `D, jS M Y H:i:s (\z=z, \W=W, \L=L, \t=t, @B) | r | y/n/j h:i:s a U w G O`
)

func main() {
	var totalHash int64 = 439041101
	totalChars := 0
	var lastSample string

	b1 := make([]byte, 0, 32)
	b2 := make([]byte, 0, 64)
	b3 := make([]byte, 0, 160)

	for r := 8; r > 0; r-- {
		ms := int64(1167613871000) + int64(r)*3600000
		var h int64 = 439041101
		chars := 0
		for i := 0; i < 4000; i++ {
			d := decomposeUtc(ms)
			b1 = formatDate(b1, d, fmtShort)
			b2 = formatDate(b2, d, fmtLong)
			b3 = formatDate(b3, d, fmtFull)
			h = (h ^ (byteAt(b1, 6) | (byteAt(b1, 8) << 8)) ^ ((byteAt(b2, 10) << 16) | (byteAt(b2, 11) << 24))) & 2147483647
			h = hashBytes(b3, h)
			chars += len(b1) + len(b2) + len(b3)
			if i == 3999 {
				lastSample = string(b1) + " | " + string(b2) + " | " + string(b3)
			}
			ms += 84266956
		}
		totalHash = (totalHash ^ h) & 2147483647
		totalChars += chars
	}
	fmt.Printf("hash=%d chars=%d\n%s\n", totalHash, totalChars, lastSample)
}
