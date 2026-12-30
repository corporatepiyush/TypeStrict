package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
)

type LzErr uint8

const (
	ErrNone LzErr = iota
	ErrBadMagic
	ErrTruncated
	ErrBadToken
	ErrBadDistance
	ErrBadLength
	ErrBadCrc
)

func (e LzErr) String() string {
	switch e {
	case ErrBadMagic:
		return "badMagic"
	case ErrTruncated:
		return "truncated"
	case ErrBadToken:
		return "badToken"
	case ErrBadDistance:
		return "badDistance"
	case ErrBadLength:
		return "badLength"
	case ErrBadCrc:
		return "badCrc"
	default:
		return "ok"
	}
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

func crc32Bytes(buf []byte) uint32 {
	crc := uint32(0xffffffff)
	for _, b := range buf {
		crc = crcTable[byte(crc)^b] ^ (crc >> 8)
	}
	return ^crc
}

func hash4(buf []byte, pos int) uint32 {
	v := uint32(buf[pos]) | uint32(buf[pos+1])<<8 | uint32(buf[pos+2])<<16 | uint32(buf[pos+3])<<24
	return (v * 2654435761) >> 20
}

func flushLits(out, src []byte, litStart, litEnd int) []byte {
	for s := litStart; s < litEnd; {
		chunk := litEnd - s
		if chunk > 255 {
			chunk = 255
		}
		out = append(out, 0, byte(chunk))
		out = append(out, src[s:s+chunk]...)
		s += chunk
	}
	return out
}

type EncodedFrame struct {
	frame     []byte
	rleTokens int64
	lzTokens  int64
	litTokens int64
	crc       uint32
}

func compressFrame(input []byte) EncodedFrame {
	n := len(input)
	limit := n - 4
	var head [4096]int32
	var prev [4096]int32
	for i := range head {
		head[i] = -1
		prev[i] = -1
	}

	out := make([]byte, 12, n/2+32)
	var rleTokens, lzTokens, litTokens int64
	pos, litStart := 0, 0

	for pos < n {
		b0 := input[pos]
		rleLen := 1
		for rleLen < 255 && pos+rleLen < n && input[pos+rleLen] == b0 {
			rleLen++
		}
		if rleLen >= 4 {
			if pos > litStart {
				out = flushLits(out, input, litStart, pos)
				litTokens++
			}
			out = append(out, 1, byte(rleLen), b0)
			rleTokens++
			if pos <= limit {
				endH := pos + rleLen
				if endH > limit+1 {
					endH = limit + 1
				}
				for p := pos; p < endH; p++ {
					h := hash4(input, p)
					prev[p&4095] = head[h]
					head[h] = int32(p)
				}
			}
			pos += rleLen
			litStart = pos
			continue
		}

		if pos <= limit {
			h := hash4(input, pos)
			cand := int(head[h])
			prev[pos&4095] = int32(cand)
			head[h] = int32(pos)

			bestDist, bestLen := 0, 0
			maxLen := n - pos
			if maxLen > 255 {
				maxLen = 255
			}
			for probes := 8; cand >= 0 && probes > 0; probes-- {
				dist := pos - cand
				if dist <= 0 || dist > 4095 {
					break
				}
				if input[cand] == b0 &&
					input[cand+1] == input[pos+1] &&
					input[cand+2] == input[pos+2] &&
					input[cand+3] == input[pos+3] {
					k := 4
					for k < maxLen && input[cand+k] == input[pos+k] {
						k++
					}
					if k > bestLen {
						bestLen = k
						bestDist = dist
						if bestLen >= 64 {
							break
						}
					}
				}
				cand = int(prev[cand&4095])
			}

			if bestLen >= 4 {
				if pos > litStart {
					out = flushLits(out, input, litStart, pos)
					litTokens++
				}
				out = append(out, 2, byte(bestDist>>8), byte(bestDist), byte(bestLen))
				lzTokens++
				endH := pos + bestLen
				if endH > limit+1 {
					endH = limit + 1
				}
				for p := pos + 1; p < endH; p++ {
					hh := hash4(input, p)
					prev[p&4095] = head[hh]
					head[hh] = int32(p)
				}
				pos += bestLen
				litStart = pos
				continue
			}
		}
		pos++
	}

	if pos > litStart {
		out = flushLits(out, input, litStart, pos)
		litTokens++
	}

	bodyLen := len(out) - 12
	crc := crc32Bytes(input)
	out[0], out[1], out[2], out[3] = 'L', 'Z', 'T', 'S'
	binary.BigEndian.PutUint32(out[4:8], uint32(n))
	binary.BigEndian.PutUint32(out[8:12], uint32(bodyLen))
	out = binary.BigEndian.AppendUint32(out, crc)

	return EncodedFrame{
		frame:     out,
		rleTokens: rleTokens,
		lzTokens:  lzTokens,
		litTokens: litTokens,
		crc:       crc,
	}
}

func decompressFrame(frame []byte) ([]byte, LzErr) {
	if len(frame) < 16 {
		return nil, ErrTruncated
	}
	if frame[0] != 'L' || frame[1] != 'Z' || frame[2] != 'T' || frame[3] != 'S' {
		return nil, ErrBadMagic
	}
	origLen := int(binary.BigEndian.Uint32(frame[4:8]))
	bodyLen := int(binary.BigEndian.Uint32(frame[8:12]))
	bodyEnd := 12 + bodyLen
	if bodyEnd+4 != len(frame) {
		return nil, ErrTruncated
	}
	expectedCrc := binary.BigEndian.Uint32(frame[bodyEnd:])

	out := make([]byte, 0, origLen)
	pos := 12
	for pos < bodyEnd {
		tag := frame[pos]
		pos++
		switch tag {
		case 0:
			if pos >= bodyEnd {
				return nil, ErrTruncated
			}
			ln := int(frame[pos])
			pos++
			if ln < 1 {
				return nil, ErrBadLength
			}
			if pos+ln > bodyEnd {
				return nil, ErrTruncated
			}
			out = append(out, frame[pos:pos+ln]...)
			pos += ln
		case 1:
			if pos+2 > bodyEnd {
				return nil, ErrTruncated
			}
			ln := int(frame[pos])
			b := frame[pos+1]
			pos += 2
			if ln < 1 {
				return nil, ErrBadLength
			}
			for k := 0; k < ln; k++ {
				out = append(out, b)
			}
		case 2:
			if pos+3 > bodyEnd {
				return nil, ErrTruncated
			}
			dist := int(frame[pos])<<8 | int(frame[pos+1])
			ln := int(frame[pos+2])
			pos += 3
			if ln < 1 {
				return nil, ErrBadLength
			}
			if dist < 1 || dist > len(out) {
				return nil, ErrBadDistance
			}
			for k := 0; k < ln; k++ {
				out = append(out, out[len(out)-dist])
			}
		default:
			return nil, ErrBadToken
		}
	}
	if len(out) != origLen {
		return nil, ErrBadLength
	}
	if crc32Bytes(out) != expectedCrc {
		return nil, ErrBadCrc
	}
	return out, ErrNone
}

var (
	levels = [...]string{"INFO ", "WARN ", "DEBUG", "ERROR"}
	routes = [...]string{"/api/v1/orders", "/api/v1/events", "/api/v1/users/profile", "/api/v2/telemetry/ingest"}
)

const hexDigits = "0123456789abcdef"

func appendHex8(dst []byte, v int64) []byte {
	var tmp [8]byte
	x := uint64(v)
	for k := 7; k >= 0; k-- {
		tmp[k] = hexDigits[x&15]
		x >>= 4
	}
	return append(dst, tmp[:]...)
}

func buildPayload(target int) []byte {
	buf := make([]byte, 0, target+256)
	for i := int64(0); len(buf) < target; i++ {
		s1 := (i*1103515245 + 12345) & 2147483647
		s2 := (s1*1103515245 + 12345) & 2147483647
		pad := "            "
		switch i % 3 {
		case 0:
			pad = "000000000000"
		case 1:
			pad = "------------"
		}
		buf = append(buf, `{"ts":`...)
		buf = strconv.AppendInt(buf, 1700000000+i*5, 10)
		buf = append(buf, `,"lvl":"`...)
		buf = append(buf, levels[i%4]...)
		buf = append(buf, `","route":"`...)
		buf = append(buf, routes[(i*3)%4]...)
		buf = append(buf, `","status":`...)
		buf = strconv.AppendInt(buf, 200+(i%5)*100, 10)
		buf = append(buf, `,"ms":`...)
		buf = strconv.AppendInt(buf, 1+(s1%250), 10)
		buf = append(buf, `,"trace":"`...)
		buf = appendHex8(buf, s1)
		buf = append(buf, `","span":"`...)
		buf = appendHex8(buf, s2)
		buf = append(buf, `","pad":"`...)
		buf = append(buf, pad...)
		buf = append(buf, `","ok":`...)
		if i%7 != 0 {
			buf = append(buf, "true"...)
		} else {
			buf = append(buf, "false"...)
		}
		buf = append(buf, "}\n"...)
	}
	return buf[:target]
}

func main() {
	payload := buildPayload(81920)
	enc0 := compressFrame(payload)

	var compLen, rle, lz, lit, verified int64
	var crc uint32
	for r := 0; r < 18; r++ {
		enc := compressFrame(payload)
		compLen = int64(len(enc.frame))
		rle = enc.rleTokens
		lz = enc.lzTokens
		lit = enc.litTokens
		crc = enc.crc
		dec, err := decompressFrame(enc.frame)
		if err == ErrNone && bytes.Equal(dec, payload) {
			verified++
		}
	}

	badMagic := append([]byte(nil), enc0.frame...)
	badMagic[0], badMagic[1], badMagic[2], badMagic[3] = 'N', 'O', 'P', 'E'
	trunc := enc0.frame[:10]
	badTok := []byte{'L', 'Z', 'T', 'S', 0, 0, 0, 4, 0, 0, 0, 1, 9, 0, 0, 0, 0}
	badDist := []byte{'L', 'Z', 'T', 'S', 0, 0, 0, 4, 0, 0, 0, 4, 2, 0, 5, 4, 0, 0, 0, 0}
	badCrc := append([]byte(nil), enc0.frame...)
	badCrc[len(badCrc)-1] ^= 255

	_, e1 := decompressFrame(badMagic)
	_, e2 := decompressFrame(trunc)
	_, e3 := decompressFrame(badTok)
	_, e4 := decompressFrame(badDist)
	_, e5 := decompressFrame(badCrc)

	ratio := float64(compLen) * 100.0 / float64(len(payload))
	fmt.Fprintf(os.Stdout, "orig=%d comp=%d ratio=%.2f%% rle=%d lz=%d lit=%d verified=%d/18 crc32=%d errs=%s,%s,%s,%s,%s\n",
		len(payload), compLen, ratio, rle, lz, lit, verified, crc, e1, e2, e3, e4, e5)
}
