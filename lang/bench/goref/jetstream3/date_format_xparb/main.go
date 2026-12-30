package main

import (
	"fmt"
	"strconv"
)

type dateParts struct {
	epochMs     int64
	year        int
	month       int // 0..11
	day         int // 1..31
	weekday     int // 0=Sun..6=Sat
	hour        int // 0..23
	minute      int // 0..59
	second      int // 0..59
	tzOffsetMin int
}

type formatToken struct {
	isCode bool
	ch     byte
	lit    string
}

var monthNames = [12]string{
	"January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}
var dayNames = [7]string{
	"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
}
var daysInMonthTbl = [12]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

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

func isLeapYear(year int) bool {
	return (year&3) == 0 && (year%100 != 0 || (year%400 == 0 && year != 0))
}

func getDaysInMonth(d dateParts) int {
	if d.month == 1 && isLeapYear(d.year) {
		return 29
	}
	return daysInMonthTbl[d.month]
}

func getDayOfYear(d dateParts) int {
	leap := isLeapYear(d.year)
	num := 0
	for i := 0; i < d.month; i++ {
		if i == 1 && leap {
			num += 29
		} else {
			num += daysInMonthTbl[i]
		}
	}
	return num + d.day - 1
}

func floorDiv7(n int) int {
	if n >= 0 {
		return n / 7
	}
	return (n - 6) / 7
}

func appendWeekOfYear(dst []byte, d dateParts) []byte {
	doy := getDayOfYear(d)
	nowDay := doy + (4 - d.weekday)
	jan1Wd := (d.weekday - (doy % 7) + 7) % 7
	thenDay := 7 - jan1Wd + 4
	wk := floorDiv7(nowDay-thenDay) + 1
	if wk < 1 {
		wk = 1
	}
	return appendPad2(dst, wk)
}

func getSuffix(day int) string {
	switch day {
	case 1, 21, 31:
		return "st"
	case 2, 22:
		return "nd"
	case 3, 23:
		return "rd"
	default:
		return "th"
	}
}

func appendGMTOffset(dst []byte, tzOffsetMin int) []byte {
	if tzOffsetMin > 0 {
		dst = append(dst, '-')
	} else {
		dst = append(dst, '+')
	}
	absMin := tzOffsetMin
	if absMin < 0 {
		absMin = -absMin
	}
	dst = appendPad2(dst, absMin/60)
	return appendPad2(dst, absMin%60)
}

func decompose(epochMs int64, tzOffsetMin int) dateParts {
	localSec := epochMs/1000 - int64(tzOffsetMin)*60
	secOfDay := int(localSec % 86400)
	days := int(localSec / 86400)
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
		epochMs:     epochMs,
		year:        year,
		month:       m1 - 1,
		day:         day,
		weekday:     (days + 4) % 7,
		hour:        secOfDay / 3600,
		minute:      (secOfDay % 3600) / 60,
		second:      secOfDay % 60,
		tzOffsetMin: tzOffsetMin,
	}
}

var formatCodeTbl = func() [256]bool {
	var t [256]bool
	for _, c := range []byte("dDjlSwzWFmMntLYyaAgGhHisOTZ") {
		t[c] = true
	}
	return t
}()

func compileFormat(fmtStr string) []formatToken {
	tokens := make([]formatToken, 0, len(fmtStr))
	lit := make([]byte, 0, len(fmtStr))
	special := false
	for i := 0; i < len(fmtStr); i++ {
		c := fmtStr[i]
		if !special && c == '\\' {
			special = true
		} else if special {
			special = false
			lit = append(lit, c)
		} else if formatCodeTbl[c] {
			if len(lit) > 0 {
				tokens = append(tokens, formatToken{lit: string(lit)})
				lit = lit[:0]
			}
			tokens = append(tokens, formatToken{isCode: true, ch: c})
		} else {
			lit = append(lit, c)
		}
	}
	if len(lit) > 0 {
		tokens = append(tokens, formatToken{lit: string(lit)})
	}
	return tokens
}

func runPlan(dst []byte, d dateParts, plan []formatToken) []byte {
	dst = dst[:0]
	for i := range plan {
		tok := &plan[i]
		if !tok.isCode {
			dst = append(dst, tok.lit...)
			continue
		}
		switch tok.ch {
		case 'd':
			dst = appendPad2(dst, d.day)
		case 'D':
			dst = append(dst, dayNames[d.weekday][:3]...)
		case 'j':
			dst = appendInt(dst, d.day)
		case 'l':
			dst = append(dst, dayNames[d.weekday]...)
		case 'S':
			dst = append(dst, getSuffix(d.day)...)
		case 'w':
			dst = appendInt(dst, d.weekday)
		case 'z':
			dst = appendInt(dst, getDayOfYear(d))
		case 'W':
			dst = appendWeekOfYear(dst, d)
		case 'F':
			dst = append(dst, monthNames[d.month]...)
		case 'm':
			dst = appendPad2(dst, d.month+1)
		case 'M':
			dst = append(dst, monthNames[d.month][:3]...)
		case 'n':
			dst = appendInt(dst, d.month+1)
		case 't':
			dst = appendInt(dst, getDaysInMonth(d))
		case 'L':
			if isLeapYear(d.year) {
				dst = append(dst, '1')
			} else {
				dst = append(dst, '0')
			}
		case 'Y':
			dst = appendInt(dst, d.year)
		case 'y':
			dst = appendPad2(dst, d.year%100)
		case 'a':
			if d.hour < 12 {
				dst = append(dst, "am"...)
			} else {
				dst = append(dst, "pm"...)
			}
		case 'A':
			if d.hour < 12 {
				dst = append(dst, "AM"...)
			} else {
				dst = append(dst, "PM"...)
			}
		case 'g':
			h12 := d.hour % 12
			if h12 == 0 {
				h12 = 12
			}
			dst = appendInt(dst, h12)
		case 'G':
			dst = appendInt(dst, d.hour)
		case 'h':
			h12 := d.hour % 12
			if h12 == 0 {
				h12 = 12
			}
			dst = appendPad2(dst, h12)
		case 'H':
			dst = appendPad2(dst, d.hour)
		case 'i':
			dst = appendPad2(dst, d.minute)
		case 's':
			dst = appendPad2(dst, d.second)
		case 'O':
			dst = appendGMTOffset(dst, d.tzOffsetMin)
		case 'T':
			if d.tzOffsetMin == 0 {
				dst = append(dst, "UTC"...)
			} else {
				dst = append(dst, "EST"...)
			}
		case 'Z':
			dst = strconv.AppendInt(dst, int64(d.tzOffsetMin*-60), 10)
		}
	}
	return dst
}

func dateFormat(dst []byte, d dateParts, fmtStr string, cache map[string][]formatToken) []byte {
	plan, ok := cache[fmtStr]
	if !ok {
		plan = compileFormat(fmtStr)
		cache[fmtStr] = plan
	}
	return runPlan(dst, d, plan)
}

var patterns = [12]string{
	"Y-m-d H:i:s",
	"Y-m-d",
	"n/j/Y",
	"l, F d, Y",
	"l, F d, Y g:i:s A",
	"F d",
	"g:i A",
	"g:i:s A",
	`Y-m-d\TH:i:s`,
	"Y-m-d H:i:sO",
	"F, Y",
	`D, jS M y \w\k W \d\a\y z \L=L \t=t h:i:s a G T Z`,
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

func main() {
	var totalHash int64 = 439041101
	totalChars := 0
	lastCached := 0
	var lastSample string

	b1 := make([]byte, 0, 32)
	b2 := make([]byte, 0, 64)
	b3 := make([]byte, 0, 128)

	for r := 12; r > 0; r-- {
		cache := make(map[string][]formatToken, 16)
		ms := int64(1167613871000) + int64(r)*3600000
		var h int64 = 439041101
		chars := 0
		for i := 0; i < 6000; i++ {
			tz := 0
			if i%2 != 0 {
				tz = 300
			}
			d := decompose(ms, tz)
			b1 = dateFormat(b1, d, "Y-m-d", cache)
			b2 = dateFormat(b2, d, "l, F d, Y g:i:s A", cache)
			b3 = dateFormat(b3, d, patterns[i%12], cache)
			h = (h ^ (byteAt(b1, 6) | (byteAt(b1, 8) << 8)) ^ ((byteAt(b2, 10) << 16) | (byteAt(b2, 11) << 24))) & 2147483647
			h = hashBytes(b3, h)
			chars += len(b1) + len(b2) + len(b3)
			if i == 5999 {
				lastSample = string(b1) + " | " + string(b2) + " | " + string(b3)
			}
			ms += 84266956
		}
		totalHash = (totalHash ^ h) & 2147483647
		totalChars += chars
		lastCached = len(cache)
	}
	fmt.Printf("hash=%d chars=%d cached=%d\n%s\n", totalHash, totalChars, lastCached, lastSample)
}
