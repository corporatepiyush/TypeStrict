package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"unicode/utf8"
)

type WireErr uint8

const (
	ErrNone WireErr = iota
	ErrEOF
	ErrVarintOverflow
	ErrBadWireType
	ErrInvalidUtf8
	ErrBadLength
)

func (e WireErr) String() string {
	switch e {
	case ErrEOF:
		return "eof"
	case ErrVarintOverflow:
		return "varintOverflow"
	case ErrBadWireType:
		return "badWireType"
	case ErrInvalidUtf8:
		return "invalidUtf8"
	case ErrBadLength:
		return "badLength"
	default:
		return "ok"
	}
}

type ProtoHeader struct {
	Seq     int64
	TraceId uint64
	Host    string
	IpHash  uint32
}

type ProtoMetrics struct {
	DeltaUs int64
	Crc     uint32
	Samples []int64
	Bitmap  uint64
}

type TelemetryMsg struct {
	Header      ProtoHeader
	Metrics     ProtoMetrics
	Severity    int64
	Service     string
	ClockSkewNs int64
	Flags       uint32
	EpochNs     uint64
	Deltas      []int64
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

func appendTag(dst []byte, fnum uint64, wt uint64) []byte {
	return appendVarint(dst, (fnum<<3)|wt)
}

func appendFixed32(dst []byte, v uint32) []byte {
	return binary.LittleEndian.AppendUint32(dst, v)
}

func appendFixed64(dst []byte, v uint64) []byte {
	return binary.LittleEndian.AppendUint64(dst, v)
}

func appendLenDelim(dst []byte, fnum uint64, payload []byte) []byte {
	dst = appendTag(dst, fnum, 2)
	dst = appendVarint(dst, uint64(len(payload)))
	return append(dst, payload...)
}

func appendStringField(dst []byte, fnum uint64, s string) []byte {
	dst = appendTag(dst, fnum, 2)
	dst = appendVarint(dst, uint64(len(s)))
	return append(dst, s...)
}

type encScratch struct {
	hdr    []byte
	met    []byte
	packed []byte
	deltas []byte
}

func encodeTelemetry(dst []byte, sc *encScratch, msg *TelemetryMsg, withUnknown bool) []byte {
	sc.hdr = sc.hdr[:0]
	sc.hdr = appendTag(sc.hdr, 1, 0)
	sc.hdr = appendVarint(sc.hdr, uint64(msg.Header.Seq))
	sc.hdr = appendTag(sc.hdr, 2, 1)
	sc.hdr = appendFixed64(sc.hdr, msg.Header.TraceId)
	sc.hdr = appendStringField(sc.hdr, 3, msg.Header.Host)
	sc.hdr = appendTag(sc.hdr, 4, 5)
	sc.hdr = appendFixed32(sc.hdr, msg.Header.IpHash)

	sc.packed = sc.packed[:0]
	for _, s := range msg.Metrics.Samples {
		sc.packed = appendVarint(sc.packed, uint64(s))
	}
	sc.met = sc.met[:0]
	sc.met = appendTag(sc.met, 1, 0)
	sc.met = appendVarint(sc.met, zigzagEncode(msg.Metrics.DeltaUs))
	sc.met = appendTag(sc.met, 2, 5)
	sc.met = appendFixed32(sc.met, msg.Metrics.Crc)
	sc.met = appendLenDelim(sc.met, 3, sc.packed)
	sc.met = appendTag(sc.met, 4, 1)
	sc.met = appendFixed64(sc.met, msg.Metrics.Bitmap)

	sc.deltas = sc.deltas[:0]
	for _, d := range msg.Deltas {
		sc.deltas = appendVarint(sc.deltas, zigzagEncode(d))
	}

	dst = appendLenDelim(dst, 1, sc.hdr)
	dst = appendLenDelim(dst, 2, sc.met)
	dst = appendTag(dst, 3, 0)
	dst = appendVarint(dst, uint64(msg.Severity))
	dst = appendStringField(dst, 4, msg.Service)
	dst = appendTag(dst, 5, 0)
	dst = appendVarint(dst, zigzagEncode(msg.ClockSkewNs))
	dst = appendTag(dst, 6, 5)
	dst = appendFixed32(dst, msg.Flags)
	dst = appendTag(dst, 7, 1)
	dst = appendFixed64(dst, msg.EpochNs)
	dst = appendLenDelim(dst, 8, sc.deltas)

	if withUnknown {
		dst = appendTag(dst, 99, 0)
		dst = appendVarint(dst, 1234567)
		dst = appendTag(dst, 100, 1)
		dst = appendFixed64(dst, msg.EpochNs^1)
		dst = appendStringField(dst, 101, "unknown-extension-payload")
		dst = appendTag(dst, 102, 5)
		dst = appendFixed32(dst, msg.Flags^255)
	}
	return dst
}

func decodeVarint(buf []byte, pos, end int) (uint64, int, WireErr) {
	var acc uint64
	for shift := uint(0); ; shift += 7 {
		if shift >= 64 {
			return 0, pos, ErrVarintOverflow
		}
		if pos >= end {
			return 0, pos, ErrEOF
		}
		b := buf[pos]
		pos++
		acc |= uint64(b&127) << shift
		if b < 128 {
			return acc, pos, ErrNone
		}
	}
}

func decodeLenDelim(buf []byte, pos, end int) ([]byte, int, WireErr) {
	l, next, err := decodeVarint(buf, pos, end)
	if err != ErrNone {
		return nil, next, err
	}
	n := int(int64(l))
	if n < 0 || next+n > end {
		return nil, next, ErrBadLength
	}
	return buf[next : next+n], next + n, ErrNone
}

func skipUnknown(buf []byte, pos, end int, wt uint64) (int, WireErr) {
	switch wt {
	case 0:
		_, next, err := decodeVarint(buf, pos, end)
		return next, err
	case 1:
		if pos+8 > end {
			return pos, ErrEOF
		}
		return pos + 8, ErrNone
	case 2:
		_, next, err := decodeLenDelim(buf, pos, end)
		return next, err
	case 5:
		if pos+4 > end {
			return pos, ErrEOF
		}
		return pos + 4, ErrNone
	default:
		return pos, ErrBadWireType
	}
}

func decodeHeader(buf []byte, h *ProtoHeader) WireErr {
	pos, end := 0, len(buf)
	for pos < end {
		tag, next, err := decodeVarint(buf, pos, end)
		if err != ErrNone {
			return err
		}
		pos = next
		fnum := tag >> 3
		wt := tag & 7
		switch {
		case fnum == 1 && wt == 0:
			v, nxt, err := decodeVarint(buf, pos, end)
			if err != ErrNone {
				return err
			}
			h.Seq = int64(v)
			pos = nxt
		case fnum == 2 && wt == 1:
			if pos+8 > end {
				return ErrEOF
			}
			h.TraceId = binary.LittleEndian.Uint64(buf[pos:])
			pos += 8
		case fnum == 3 && wt == 2:
			d, nxt, err := decodeLenDelim(buf, pos, end)
			if err != ErrNone {
				return err
			}
			if !utf8.Valid(d) {
				return ErrInvalidUtf8
			}
			h.Host = string(d)
			pos = nxt
		case fnum == 4 && wt == 5:
			if pos+4 > end {
				return ErrEOF
			}
			h.IpHash = binary.LittleEndian.Uint32(buf[pos:])
			pos += 4
		default:
			nxt, err := skipUnknown(buf, pos, end, wt)
			if err != ErrNone {
				return err
			}
			pos = nxt
		}
	}
	return ErrNone
}

func decodeMetrics(buf []byte, m *ProtoMetrics) WireErr {
	pos, end := 0, len(buf)
	for pos < end {
		tag, next, err := decodeVarint(buf, pos, end)
		if err != ErrNone {
			return err
		}
		pos = next
		fnum := tag >> 3
		wt := tag & 7
		switch {
		case fnum == 1 && wt == 0:
			v, nxt, err := decodeVarint(buf, pos, end)
			if err != ErrNone {
				return err
			}
			m.DeltaUs = zigzagDecode(v)
			pos = nxt
		case fnum == 2 && wt == 5:
			if pos+4 > end {
				return ErrEOF
			}
			m.Crc = binary.LittleEndian.Uint32(buf[pos:])
			pos += 4
		case fnum == 3 && wt == 2:
			d, nxt, err := decodeLenDelim(buf, pos, end)
			if err != ErrNone {
				return err
			}
			p, pe := 0, len(d)
			for p < pe {
				v, p2, err := decodeVarint(d, p, pe)
				if err != ErrNone {
					return err
				}
				m.Samples = append(m.Samples, int64(v))
				p = p2
			}
			pos = nxt
		case fnum == 4 && wt == 1:
			if pos+8 > end {
				return ErrEOF
			}
			m.Bitmap = binary.LittleEndian.Uint64(buf[pos:])
			pos += 8
		default:
			nxt, err := skipUnknown(buf, pos, end, wt)
			if err != ErrNone {
				return err
			}
			pos = nxt
		}
	}
	return ErrNone
}

func decodeTelemetry(buf []byte) (TelemetryMsg, int64, WireErr) {
	var msg TelemetryMsg
	msg.Metrics.Samples = make([]int64, 0, 56)
	msg.Deltas = make([]int64, 0, 44)
	pos, end := 0, len(buf)
	var skipped int64
	for pos < end {
		tag, next, err := decodeVarint(buf, pos, end)
		if err != ErrNone {
			return msg, skipped, err
		}
		pos = next
		fnum := tag >> 3
		wt := tag & 7
		switch {
		case fnum == 1 && wt == 2:
			d, nxt, err := decodeLenDelim(buf, pos, end)
			if err != ErrNone {
				return msg, skipped, err
			}
			if err := decodeHeader(d, &msg.Header); err != ErrNone {
				return msg, skipped, err
			}
			pos = nxt
		case fnum == 2 && wt == 2:
			d, nxt, err := decodeLenDelim(buf, pos, end)
			if err != ErrNone {
				return msg, skipped, err
			}
			if err := decodeMetrics(d, &msg.Metrics); err != ErrNone {
				return msg, skipped, err
			}
			pos = nxt
		case fnum == 3 && wt == 0:
			v, nxt, err := decodeVarint(buf, pos, end)
			if err != ErrNone {
				return msg, skipped, err
			}
			msg.Severity = int64(v)
			pos = nxt
		case fnum == 4 && wt == 2:
			d, nxt, err := decodeLenDelim(buf, pos, end)
			if err != ErrNone {
				return msg, skipped, err
			}
			if !utf8.Valid(d) {
				return msg, skipped, ErrInvalidUtf8
			}
			msg.Service = string(d)
			pos = nxt
		case fnum == 5 && wt == 0:
			v, nxt, err := decodeVarint(buf, pos, end)
			if err != ErrNone {
				return msg, skipped, err
			}
			msg.ClockSkewNs = zigzagDecode(v)
			pos = nxt
		case fnum == 6 && wt == 5:
			if pos+4 > end {
				return msg, skipped, ErrEOF
			}
			msg.Flags = binary.LittleEndian.Uint32(buf[pos:])
			pos += 4
		case fnum == 7 && wt == 1:
			if pos+8 > end {
				return msg, skipped, ErrEOF
			}
			msg.EpochNs = binary.LittleEndian.Uint64(buf[pos:])
			pos += 8
		case fnum == 8 && wt == 2:
			d, nxt, err := decodeLenDelim(buf, pos, end)
			if err != ErrNone {
				return msg, skipped, err
			}
			p, pe := 0, len(d)
			for p < pe {
				v, p2, err := decodeVarint(d, p, pe)
				if err != ErrNone {
					return msg, skipped, err
				}
				msg.Deltas = append(msg.Deltas, zigzagDecode(v))
				p = p2
			}
			pos = nxt
		default:
			nxt, err := skipUnknown(buf, pos, end, wt)
			if err != ErrNone {
				return msg, skipped, err
			}
			pos = nxt
			skipped++
		}
	}
	return msg, skipped, ErrNone
}

func msgEqual(a, b *TelemetryMsg) bool {
	return a.Header == b.Header &&
		a.Metrics.DeltaUs == b.Metrics.DeltaUs &&
		a.Metrics.Crc == b.Metrics.Crc &&
		a.Metrics.Bitmap == b.Metrics.Bitmap &&
		a.Severity == b.Severity &&
		a.Service == b.Service &&
		a.ClockSkewNs == b.ClockSkewNs &&
		a.Flags == b.Flags &&
		a.EpochNs == b.EpochNs &&
		slices.Equal(a.Metrics.Samples, b.Metrics.Samples) &&
		slices.Equal(a.Deltas, b.Deltas)
}

func transformMessage(m TelemetryMsg) (TelemetryMsg, int64) {
	var errCount int64
	if !(m.Header.Seq >= 0 && m.Header.Seq < 10000000) {
		errCount++
	}
	if !(m.Severity >= 0 && m.Severity <= 5) {
		errCount++
	}
	if len(m.Header.Host) < 3 {
		errCount++
	}
	if len(m.Metrics.Samples) == 0 {
		errCount++
	}
	if errCount > 0 {
		return m, errCount
	}
	out := m
	out.Header.Seq++
	out.Header.Host += ".v2"
	out.Metrics.DeltaUs -= 37
	out.ClockSkewNs += 125
	out.Severity = (out.Severity + 1) % 6
	return out, 0
}

var (
	hosts = [...]string{"edge-01", "edge-02", "core-01", "core-02", "gw-eu01", "gw-ap01"}
	svcs  = [...]string{"telemetry", "payments", "catalog", "indexer", "auth-svc"}
)

func makeMsg(i int64) TelemetryMsg {
	hiTrace := uint64(1000+(i%997)) << 32
	loTrace := uint64(uint32(2654435761 + i*17))
	hiBmp := uint64((i*73)%65536) << 32
	loBmp := uint64(uint32((i*9973 + 12345) % 4294967295))
	samples := make([]int64, 56)
	for j := int64(0); j < 56; j++ {
		samples[j] = 10 + ((i*17 + j*131) % 8192)
	}
	deltas := make([]int64, 44)
	for j := int64(0); j < 44; j++ {
		deltas[j] = ((i*29 + j*97) % 2001) - 1000
	}
	sev := i % 6
	if i%250 == 249 {
		sev = 99
	}
	return TelemetryMsg{
		Header: ProtoHeader{
			Seq:     i,
			TraceId: hiTrace | loTrace,
			Host:    hosts[i%6],
			IpHash:  uint32(167772161 + i*257),
		},
		Metrics: ProtoMetrics{
			DeltaUs: ((i * 313) % 40001) - 20000,
			Crc:     uint32(305419896 + i*4099),
			Samples: samples,
			Bitmap:  hiBmp | loBmp,
		},
		Severity:    sev,
		Service:     svcs[(i*3)%5],
		ClockSkewNs: ((i * 919) % 2000001) - 1000000,
		Flags:       uint32(i*131071 + 42),
		EpochNs:     uint64(1700000000+i) * 1000000,
		Deltas:      deltas,
	}
}

func fnvUpdate(buf []byte, h uint32) uint32 {
	for _, b := range buf {
		h ^= uint32(b)
		h *= 16777619
	}
	return h
}

func main() {
	var wire1Bytes, wire2Bytes, validCount, invalidCount, skippedFields, roundTripOk, sampleSum, deltaSum int64
	checksum := uint32(2166136261)
	wire1Buf := make([]byte, 0, 256)
	wire2Buf := make([]byte, 0, 256)
	var sc encScratch

	for i := int64(0); i < 6000; i++ {
		orig := makeMsg(i)
		wire1 := encodeTelemetry(wire1Buf[:0], &sc, &orig, i%3 == 0)
		d1, skipped, err := decodeTelemetry(wire1)
		if err != ErrNone {
			continue
		}
		same1 := msgEqual(&d1, &orig)
		wire1Bytes += int64(len(wire1))
		skippedFields += skipped
		tx, errCnt := transformMessage(d1)
		if errCnt == 0 {
			validCount++
			wire2 := encodeTelemetry(wire2Buf[:0], &sc, &tx, false)
			wire2Bytes += int64(len(wire2))
			checksum = fnvUpdate(wire2, checksum)
			d2, _, err2 := decodeTelemetry(wire2)
			if err2 == ErrNone {
				if same1 && msgEqual(&d2, &tx) {
					roundTripOk++
				}
				for _, s := range d2.Metrics.Samples {
					sampleSum += s
				}
				for _, dl := range d2.Deltas {
					deltaSum += dl
				}
				deltaSum += d2.Metrics.DeltaUs + d2.ClockSkewNs
			}
		} else {
			invalidCount += errCnt
			if same1 {
				roundTripOk++
			}
		}
	}

	_, _, e1 := decodeTelemetry([]byte{48, 1, 2})
	_, _, e2 := decodeTelemetry([]byte{24, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 1})
	_, _, e3 := decodeTelemetry([]byte{11})
	fmt.Fprintf(os.Stdout, "msgs=6000 wire1=%d wire2=%d valid=%d invalid=%d skipped=%d ok=%d sampleSum=%d deltaSum=%d checksum=%d errs=%s,%s,%s\n",
		wire1Bytes, wire2Bytes, validCount, invalidCount, skippedFields, roundTripOk, sampleSum, deltaSum, checksum, e1, e2, e3)
}
