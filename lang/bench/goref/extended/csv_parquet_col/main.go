package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type TableErr uint8

const (
	ErrNone TableErr = iota
	ErrBadCsv
	ErrBadMagic
	ErrTruncated
	ErrBadUtf8
	ErrBadDictIdx
	ErrBadCrc
)

func (e TableErr) String() string {
	switch e {
	case ErrBadCsv:
		return "badCsv"
	case ErrBadMagic:
		return "badMagic"
	case ErrTruncated:
		return "truncated"
	case ErrBadUtf8:
		return "badUtf8"
	case ErrBadDictIdx:
		return "badDictIdx"
	case ErrBadCrc:
		return "badCrc"
	default:
		return "ok"
	}
}

type Row struct {
	Region    string
	Timestamp int64
	Amount    float64
	Latency   float64
	Active    bool
}

var crcTable [256]uint32

func init() {
	for i := uint32(0); i < 256; i++ {
		c := i
		for bit := 0; bit < 8; bit++ {
			if (c & 1) != 0 {
				c = (c >> 1) ^ 0xedb88320
			} else {
				c >>= 1
			}
		}
		crcTable[i] = c
	}
}

func crc32Range(buf []byte, start, end int) uint32 {
	crc := uint32(0xffffffff)
	for i := start; i < end; i++ {
		crc = crcTable[byte(crc)^buf[i]] ^ (crc >> 8)
	}
	return ^crc
}

var regions = [...]string{
	"us-east", "us-west", "eu-central", "eu-west",
	"ap-south", "ap-northeast", "sa-east", "ca-central",
}

func buildCsv(n int) []byte {
	buf := make([]byte, 0, n*48)
	buf = append(buf, "region,timestamp,amount,latency,active"...)
	for i := 0; i < n; i++ {
		reg := regions[(i*5+(i/13))%8]
		ts := int64(1700000000) + int64(i)*7 + int64((i*19)%21) - 10
		amount := float64(100+((i*73+(i%11)*29)%19900)) / 4.0
		latency := 0.125 + float64((i*53+(i%17)*19)%799)*0.25
		active := ((i / 7) + (i / 19)) % 3 != 0
		buf = append(buf, '\n')
		buf = append(buf, reg...)
		buf = append(buf, ',')
		buf = strconv.AppendInt(buf, ts, 10)
		buf = append(buf, ',')
		buf = strconv.AppendFloat(buf, amount, 'f', 2, 64)
		buf = append(buf, ',')
		buf = strconv.AppendFloat(buf, latency, 'f', 3, 64)
		buf = append(buf, ',')
		buf = strconv.AppendBool(buf, active)
	}
	return buf
}

func parseCsv(data []byte) ([]Row, TableErr) {
	s := string(data)
	nl := strings.IndexByte(s, '\n')
	if nl < 0 || s[:nl] != "region,timestamp,amount,latency,active" {
		return nil, ErrBadCsv
	}
	rows := make([]Row, 0, 15000)
	pos := nl + 1
	n := len(s)
	for pos <= n {
		end := strings.IndexByte(s[pos:], '\n')
		var line string
		if end < 0 {
			line = s[pos:]
			pos = n + 1
		} else {
			line = s[pos : pos+end]
			pos += end + 1
		}
		c1 := strings.IndexByte(line, ',')
		if c1 < 0 {
			return nil, ErrBadCsv
		}
		r1 := line[c1+1:]
		c2 := strings.IndexByte(r1, ',')
		if c2 < 0 {
			return nil, ErrBadCsv
		}
		r2 := r1[c2+1:]
		c3 := strings.IndexByte(r2, ',')
		if c3 < 0 {
			return nil, ErrBadCsv
		}
		r3 := r2[c3+1:]
		c4 := strings.IndexByte(r3, ',')
		if c4 < 0 {
			return nil, ErrBadCsv
		}
		reg := line[:c1]
		ts, err1 := strconv.ParseInt(r1[:c2], 10, 64)
		if err1 != nil {
			return nil, ErrBadCsv
		}
		amt, err2 := strconv.ParseFloat(r2[:c3], 64)
		if err2 != nil {
			return nil, ErrBadCsv
		}
		lat, err3 := strconv.ParseFloat(r3[:c4], 64)
		if err3 != nil {
			return nil, ErrBadCsv
		}
		actStr := r3[c4+1:]
		var act bool
		if actStr == "true" {
			act = true
		} else if actStr == "false" {
			act = false
		} else {
			return nil, ErrBadCsv
		}
		rows = append(rows, Row{Region: reg, Timestamp: ts, Amount: amt, Latency: lat, Active: act})
	}
	return rows, ErrNone
}

func zigzagEncode(n int64) uint64 {
	return uint64((n << 1) ^ (n >> 63))
}

func zigzagDecode(u uint64) int64 {
	return int64((u >> 1) ^ -(u & 1))
}

func appendVarint(dst []byte, v uint64) []byte {
	for v >= 0x80 {
		dst = append(dst, byte(v)|0x80)
		v >>= 7
	}
	return append(dst, byte(v))
}

func encodePartition(dst []byte, rows []Row) []byte {
	count := len(rows)
	dictMap := make(map[string]byte, 16)
	dictEntries := make([]string, 0, 16)
	ids := make([]byte, count)
	for i := 0; i < count; i++ {
		reg := rows[i].Region
		id, ok := dictMap[reg]
		if !ok {
			id = byte(len(dictEntries))
			dictMap[reg] = id
			dictEntries = append(dictEntries, reg)
		}
		ids[i] = id
	}
	c0 := make([]byte, 0, count+128)
	c0 = binary.BigEndian.AppendUint16(c0, uint16(len(dictEntries)))
	for _, s := range dictEntries {
		c0 = binary.BigEndian.AppendUint16(c0, uint16(len(s)))
		c0 = append(c0, s...)
	}
	c0 = append(c0, ids...)

	c1 := make([]byte, 0, count*2+16)
	if count > 0 {
		prev := rows[0].Timestamp
		c1 = appendVarint(c1, zigzagEncode(prev))
		for i := 1; i < count; i++ {
			cur := rows[i].Timestamp
			c1 = appendVarint(c1, zigzagEncode(cur-prev))
			prev = cur
		}
	}

	c2 := make([]byte, count*4)
	for i := 0; i < count; i++ {
		cents := int32(math.Round(rows[i].Amount * 100.0))
		binary.BigEndian.PutUint32(c2[i*4:], uint32(cents))
	}

	c3 := make([]byte, count*4)
	for i := 0; i < count; i++ {
		us := uint32(math.Round(rows[i].Latency * 1000.0))
		binary.BigEndian.PutUint32(c3[i*4:], us)
	}

	c4 := make([]byte, 0, count/2+8)
	if count > 0 {
		curVal := rows[0].Active
		curLen := 1
		for i := 1; i < count; i++ {
			v := rows[i].Active
			if v == curVal && curLen < 255 {
				curLen++
			} else {
				b := byte(0)
				if curVal {
					b = 1
				}
				c4 = append(c4, byte(curLen), b)
				curVal = v
				curLen = 1
			}
		}
		b := byte(0)
		if curVal {
			b = 1
		}
		c4 = append(c4, byte(curLen), b)
	}

	dst = binary.BigEndian.AppendUint32(dst, uint32(count))
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(c0)))
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(c1)))
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(c2)))
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(c3)))
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(c4)))
	dst = append(dst, c0...)
	dst = append(dst, c1...)
	dst = append(dst, c2...)
	dst = append(dst, c3...)
	dst = append(dst, c4...)
	return dst
}

func encodeTable(rows []Row) []byte {
	const chunkSize = 3000
	numParts := (len(rows) + chunkSize - 1) / chunkSize
	out := make([]byte, 0, len(rows)*14)
	out = append(out, 'C', 'O', 'L', 'T')
	out = binary.BigEndian.AppendUint16(out, 1)
	out = binary.BigEndian.AppendUint32(out, uint32(len(rows)))
	out = binary.BigEndian.AppendUint16(out, uint16(numParts))
	for start := 0; start < len(rows); start += chunkSize {
		end := start + chunkSize
		if end > len(rows) {
			end = len(rows)
		}
		out = encodePartition(out, rows[start:end])
	}
	crc := crc32Range(out, 0, len(out))
	return binary.BigEndian.AppendUint32(out, crc)
}

func decodeVarint(buf []byte, pos, end int) (uint64, int, TableErr) {
	var acc uint64
	for shift := uint(0); ; shift += 7 {
		if shift >= 64 || pos >= end {
			return 0, pos, ErrTruncated
		}
		b := buf[pos]
		pos++
		acc |= uint64(b&127) << shift
		if b < 128 {
			return acc, pos, ErrNone
		}
	}
}

func decodeTable(buf []byte) ([]Row, TableErr) {
	if len(buf) < 16 {
		return nil, ErrTruncated
	}
	if buf[0] != 'C' || buf[1] != 'O' || buf[2] != 'L' || buf[3] != 'T' {
		return nil, ErrBadMagic
	}
	bodyEnd := len(buf) - 4
	expectedCrc := binary.BigEndian.Uint32(buf[bodyEnd:])
	if crc32Range(buf, 0, bodyEnd) != expectedCrc {
		return nil, ErrBadCrc
	}
	totalRows := int(binary.BigEndian.Uint32(buf[6:10]))
	partCnt := int(binary.BigEndian.Uint16(buf[10:12]))
	rows := make([]Row, 0, totalRows)
	pos := 12

	for p := 0; p < partCnt; p++ {
		if pos+24 > bodyEnd {
			return nil, ErrTruncated
		}
		rc := int(binary.BigEndian.Uint32(buf[pos : pos+4]))
		l0 := int(binary.BigEndian.Uint32(buf[pos+4 : pos+8]))
		l1 := int(binary.BigEndian.Uint32(buf[pos+8 : pos+12]))
		l2 := int(binary.BigEndian.Uint32(buf[pos+12 : pos+16]))
		l3 := int(binary.BigEndian.Uint32(buf[pos+16 : pos+20]))
		l4 := int(binary.BigEndian.Uint32(buf[pos+20 : pos+24]))
		s0 := pos + 24
		s1 := s0 + l0
		s2 := s1 + l1
		s3 := s2 + l2
		s4 := s3 + l3
		s5 := s4 + l4
		if s5 > bodyEnd {
			return nil, ErrTruncated
		}

		// Col 0
		if s0+2 > s1 {
			return nil, ErrTruncated
		}
		dCnt := int(binary.BigEndian.Uint16(buf[s0 : s0+2]))
		dp := s0 + 2
		dictEntries := make([]string, dCnt)
		for i := 0; i < dCnt; i++ {
			if dp+2 > s1 {
				return nil, ErrTruncated
			}
			sl := int(binary.BigEndian.Uint16(buf[dp : dp+2]))
			dp += 2
			if dp+sl > s1 {
				return nil, ErrTruncated
			}
			raw := buf[dp : dp+sl]
			if !utf8.Valid(raw) {
				return nil, ErrBadUtf8
			}
			dictEntries[i] = string(raw)
			dp += sl
		}
		if dp+rc > s1 {
			return nil, ErrTruncated
		}

		base := len(rows)
		rows = append(rows, make([]Row, rc)...)
		for i := 0; i < rc; i++ {
			id := int(buf[dp+i])
			if id >= dCnt {
				return nil, ErrBadDictIdx
			}
			rows[base+i].Region = dictEntries[id]
		}

		// Col 1
		tp := s1
		if rc > 0 {
			u0, nxt, err := decodeVarint(buf, tp, s2)
			if err != ErrNone {
				return nil, err
			}
			cur := zigzagDecode(u0)
			rows[base].Timestamp = cur
			tp = nxt
			for i := 1; i < rc; i++ {
				ud, nxt2, err := decodeVarint(buf, tp, s2)
				if err != ErrNone {
					return nil, err
				}
				cur += zigzagDecode(ud)
				rows[base+i].Timestamp = cur
				tp = nxt2
			}
		}

		// Col 2
		if s2+rc*4 > s3 {
			return nil, ErrTruncated
		}
		for i := 0; i < rc; i++ {
			cents := int32(binary.BigEndian.Uint32(buf[s2+i*4:]))
			rows[base+i].Amount = float64(cents) / 100.0
		}

		// Col 3
		if s3+rc*4 > s4 {
			return nil, ErrTruncated
		}
		for i := 0; i < rc; i++ {
			us := binary.BigEndian.Uint32(buf[s3+i*4:])
			rows[base+i].Latency = float64(us) / 1000.0
		}

		// Col 4
		ap := s4
		filled := 0
		for ap < s5 {
			if ap+2 > s5 {
				return nil, ErrTruncated
			}
			cnt := int(buf[ap])
			val := buf[ap+1] != 0
			ap += 2
			if filled+cnt > rc {
				return nil, ErrTruncated
			}
			for k := 0; k < cnt; k++ {
				rows[base+filled+k].Active = val
			}
			filled += cnt
		}
		if filled != rc {
			return nil, ErrTruncated
		}
		pos = s5
	}

	if pos != bodyEnd || len(rows) != totalRows {
		return nil, ErrTruncated
	}
	return rows, ErrNone
}

type RegAgg struct {
	count  int
	active int
	amtSum float64
	latMin float64
	latMax float64
}

func runAnalytics(rows []Row) string {
	groups := make(map[string]*RegAgg, 8)
	var hist [10]int64
	allLats := make([]float64, len(rows))
	var latSum, runEnd float64
	var runCents, runCheck int64

	for i := range rows {
		r := &rows[i]
		g, ok := groups[r.Region]
		if !ok {
			g = &RegAgg{latMin: math.Inf(1), latMax: math.Inf(-1)}
			groups[r.Region] = g
		}
		g.count++
		if r.Active {
			g.active++
		}
		g.amtSum += r.Amount
		if r.Latency < g.latMin {
			g.latMin = r.Latency
		}
		if r.Latency > g.latMax {
			g.latMax = r.Latency
		}

		allLats[i] = r.Latency
		latSum += r.Latency
		if r.Latency >= 0.0 && r.Latency < 200.0 {
			bin := int((r.Latency / 200.0) * 10.0)
			if bin > 9 {
				bin = 9
			}
			hist[bin]++
		}
		runCents += int64(math.Round(r.Amount * 100.0))
		if i%100 == 0 {
			runCheck += runCents
		}
		runEnd += r.Amount
	}

	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var sb strings.Builder
	sb.WriteString("hist=[")
	for i := 0; i < 10; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatInt(hist[i], 10))
	}
	slices.Sort(allLats)
	p50 := allLats[7500]
	p95 := allLats[14250]
	latMean := latSum / float64(len(rows))
	fmt.Fprintf(&sb, "] latMean=%.3f p50=%.3f p95=%.3f runEnd=%.2f runChk=%d regions=[", latMean, p50, p95, runEnd, runCheck)
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte(';')
		}
		g := groups[k]
		fmt.Fprintf(&sb, "%s:%d/%d/%.2f/%.2f/%.3f..%.3f", k, g.count, g.active, g.amtSum, g.amtSum/float64(g.count), g.latMin, g.latMax)
	}
	sb.WriteByte(']')
	return sb.String()
}

func main() {
	csv := buildCsv(15000)
	var rowsLen, colBytes, losslessCount int
	var crc uint32
	var lastQuery string
	var sampleBin []byte

	for r := 0; r < 4; r++ {
		parsed, err := parseCsv(csv)
		if err != ErrNone {
			fmt.Fprintf(os.Stdout, "csv error: %s\n", err)
			return
		}
		bin := encodeTable(parsed)
		sampleBin = bin
		crc = crc32Range(bin, 0, len(bin)-4)
		colBytes = len(bin)
		decoded, derr := decodeTable(bin)
		if derr != ErrNone {
			fmt.Fprintf(os.Stdout, "decode error: %s\n", derr)
			return
		}
		rowsLen = len(decoded)
		if slices.Equal(decoded, parsed) {
			losslessCount++
		}
		lastQuery = runAnalytics(decoded)
	}

	badMagic := append([]byte(nil), sampleBin...)
	badMagic[0], badMagic[1], badMagic[2], badMagic[3] = 'N', 'O', 'P', 'E'
	trunc := sampleBin[:10]
	badCrc := append([]byte(nil), sampleBin...)
	badCrc[len(badCrc)-1] ^= 255
	_, e1 := decodeTable(badMagic)
	_, e2 := decodeTable(trunc)
	_, e3 := decodeTable(badCrc)

	fmt.Fprintf(os.Stdout, "rows=%d csvBytes=%d colBytes=%d lossless=%d/4 crc32=%d errs=%s,%s,%s %s\n",
		rowsLen, len(csv), colBytes, losslessCount, crc, e1, e2, e3, lastQuery)
}
