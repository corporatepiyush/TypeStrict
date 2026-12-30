package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"unicode/utf8"
)

type CborKind uint8

const (
	KindUint CborKind = iota
	KindNint
	KindBytes
	KindText
	KindArray
	KindMap
	KindBool
	KindNull
)

type CborErr uint8

const (
	ErrNone CborErr = iota
	ErrEOF
	ErrInvalidUtf8
	ErrBadHeader
)

func (e CborErr) String() string {
	switch e {
	case ErrEOF:
		return "eof"
	case ErrInvalidUtf8:
		return "invalidUtf8"
	case ErrBadHeader:
		return "badHeader"
	default:
		return "ok"
	}
}

type CborEntry struct {
	Key   CborVal
	Value CborVal
}

type CborVal struct {
	Kind    CborKind
	IntVal  int64
	BoolVal bool
	Bytes   []byte
	Text    string
	Items   []CborVal
	Entries []CborEntry
}

func appendHead(dst []byte, major byte, arg uint64) []byte {
	mt := major << 5
	switch {
	case arg < 24:
		return append(dst, mt|byte(arg))
	case arg <= 0xff:
		return append(dst, mt|24, byte(arg))
	case arg <= 0xffff:
		return append(dst, mt|25, byte(arg>>8), byte(arg))
	case arg <= 0xffffffff:
		return append(dst, mt|26, byte(arg>>24), byte(arg>>16), byte(arg>>8), byte(arg))
	default:
		return append(dst, mt|27,
			byte(arg>>56), byte(arg>>48), byte(arg>>40), byte(arg>>32),
			byte(arg>>24), byte(arg>>16), byte(arg>>8), byte(arg),
		)
	}
}

func appendCbor(dst []byte, v *CborVal) []byte {
	switch v.Kind {
	case KindUint:
		return appendHead(dst, 0, uint64(v.IntVal))
	case KindNint:
		return appendHead(dst, 1, uint64(-1-v.IntVal))
	case KindBytes:
		dst = appendHead(dst, 2, uint64(len(v.Bytes)))
		return append(dst, v.Bytes...)
	case KindText:
		dst = appendHead(dst, 3, uint64(len(v.Text)))
		return append(dst, v.Text...)
	case KindArray:
		dst = appendHead(dst, 4, uint64(len(v.Items)))
		for i := range v.Items {
			dst = appendCbor(dst, &v.Items[i])
		}
		return dst
	case KindMap:
		dst = appendHead(dst, 5, uint64(len(v.Entries)))
		for i := range v.Entries {
			dst = appendCbor(dst, &v.Entries[i].Key)
			dst = appendCbor(dst, &v.Entries[i].Value)
		}
		return dst
	case KindBool:
		if v.BoolVal {
			return append(dst, 245)
		}
		return append(dst, 244)
	case KindNull:
		return append(dst, 246)
	}
	return dst
}

func readArg(buf []byte, pos int, ai byte) (int64, int, CborErr) {
	switch {
	case ai < 24:
		return int64(ai), pos, ErrNone
	case ai == 24:
		if pos+1 > len(buf) {
			return 0, pos, ErrEOF
		}
		return int64(buf[pos]), pos + 1, ErrNone
	case ai == 25:
		if pos+2 > len(buf) {
			return 0, pos, ErrEOF
		}
		return int64(binary.BigEndian.Uint16(buf[pos:])), pos + 2, ErrNone
	case ai == 26:
		if pos+4 > len(buf) {
			return 0, pos, ErrEOF
		}
		return int64(binary.BigEndian.Uint32(buf[pos:])), pos + 4, ErrNone
	case ai == 27:
		if pos+8 > len(buf) {
			return 0, pos, ErrEOF
		}
		u := binary.BigEndian.Uint64(buf[pos:])
		if u >= (1 << 63) {
			return 0, pos, ErrBadHeader
		}
		return int64(u), pos + 8, ErrNone
	default:
		return 0, pos, ErrBadHeader
	}
}

func decodeAt(buf []byte, pos int) (CborVal, int, CborErr) {
	if pos >= len(buf) {
		return CborVal{}, pos, ErrEOF
	}
	head := buf[pos]
	pos++
	major := head >> 5
	ai := head & 31
	switch major {
	case 0:
		arg, next, err := readArg(buf, pos, ai)
		if err != ErrNone {
			return CborVal{}, next, err
		}
		return CborVal{Kind: KindUint, IntVal: arg}, next, ErrNone
	case 1:
		arg, next, err := readArg(buf, pos, ai)
		if err != ErrNone {
			return CborVal{}, next, err
		}
		return CborVal{Kind: KindNint, IntVal: -1 - arg}, next, ErrNone
	case 2:
		arg, next, err := readArg(buf, pos, ai)
		if err != ErrNone {
			return CborVal{}, next, err
		}
		if arg < 0 || next+int(arg) > len(buf) {
			return CborVal{}, next, ErrEOF
		}
		return CborVal{Kind: KindBytes, Bytes: buf[next : next+int(arg)]}, next + int(arg), ErrNone
	case 3:
		arg, next, err := readArg(buf, pos, ai)
		if err != ErrNone {
			return CborVal{}, next, err
		}
		if arg < 0 || next+int(arg) > len(buf) {
			return CborVal{}, next, ErrEOF
		}
		sl := buf[next : next+int(arg)]
		if !utf8.Valid(sl) {
			return CborVal{}, next, ErrInvalidUtf8
		}
		return CborVal{Kind: KindText, Text: string(sl)}, next + int(arg), ErrNone
	case 4:
		arg, next, err := readArg(buf, pos, ai)
		if err != ErrNone {
			return CborVal{}, next, err
		}
		n := int(arg)
		items := make([]CborVal, n)
		cur := next
		for i := 0; i < n; i++ {
			v, nxt, err := decodeAt(buf, cur)
			if err != ErrNone {
				return CborVal{}, nxt, err
			}
			items[i] = v
			cur = nxt
		}
		return CborVal{Kind: KindArray, Items: items}, cur, ErrNone
	case 5:
		arg, next, err := readArg(buf, pos, ai)
		if err != ErrNone {
			return CborVal{}, next, err
		}
		n := int(arg)
		entries := make([]CborEntry, n)
		cur := next
		for i := 0; i < n; i++ {
			k, nxt, err := decodeAt(buf, cur)
			if err != ErrNone {
				return CborVal{}, nxt, err
			}
			v, nxt2, err := decodeAt(buf, nxt)
			if err != ErrNone {
				return CborVal{}, nxt2, err
			}
			entries[i] = CborEntry{Key: k, Value: v}
			cur = nxt2
		}
		return CborVal{Kind: KindMap, Entries: entries}, cur, ErrNone
	case 7:
		switch ai {
		case 20:
			return CborVal{Kind: KindBool, BoolVal: false}, pos, ErrNone
		case 21:
			return CborVal{Kind: KindBool, BoolVal: true}, pos, ErrNone
		case 22:
			return CborVal{Kind: KindNull}, pos, ErrNone
		default:
			return CborVal{}, pos, ErrBadHeader
		}
	default:
		return CborVal{}, pos, ErrBadHeader
	}
}

func decodeCbor(buf []byte) (CborVal, CborErr) {
	v, next, err := decodeAt(buf, 0)
	if err != ErrNone {
		return CborVal{}, err
	}
	if next != len(buf) {
		return CborVal{}, ErrBadHeader
	}
	return v, ErrNone
}

func cborEqual(a, b *CborVal) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case KindUint, KindNint:
		return a.IntVal == b.IntVal
	case KindBool:
		return a.BoolVal == b.BoolVal
	case KindNull:
		return true
	case KindBytes:
		return bytes.Equal(a.Bytes, b.Bytes)
	case KindText:
		return a.Text == b.Text
	case KindArray:
		if len(a.Items) != len(b.Items) {
			return false
		}
		for i := range a.Items {
			if !cborEqual(&a.Items[i], &b.Items[i]) {
				return false
			}
		}
		return true
	case KindMap:
		if len(a.Entries) != len(b.Entries) {
			return false
		}
		for i := range a.Entries {
			if !cborEqual(&a.Entries[i].Key, &b.Entries[i].Key) || !cborEqual(&a.Entries[i].Value, &b.Entries[i].Value) {
				return false
			}
		}
		return true
	}
	return false
}

type DocStats struct {
	nodes     int64
	uintSum   int64
	nintSum   int64
	byteCount int64
}

func walkStats(v *CborVal, s *DocStats) {
	s.nodes++
	switch v.Kind {
	case KindUint:
		s.uintSum += v.IntVal
	case KindNint:
		s.nintSum += v.IntVal
	case KindBytes:
		s.byteCount += int64(len(v.Bytes))
	case KindText:
		s.byteCount += int64(utf8.RuneCountInString(v.Text))
	case KindArray:
		for i := range v.Items {
			walkStats(&v.Items[i], s)
		}
	case KindMap:
		for i := range v.Entries {
			walkStats(&v.Entries[i].Key, s)
			walkStats(&v.Entries[i].Value, s)
		}
	}
}

var (
	regions  = [...]string{"us-east", "us-west", "eu-central", "ap-south", "ca-central"}
	services = [...]string{"ingest", "router", "storage", "billing", "auth-α", "search-β"}
	ops      = [...]string{"db.query", "rpc.call", "cache.get", "auth.verify", "queue.push"}
)

func makeSpan(docIdx, spanIdx int64) CborVal {
	seed := docIdx*7 + spanIdx*13
	plen := int(10 + (seed % 12))
	payload := make([]byte, plen)
	for j := 0; j < plen; j++ {
		payload[j] = byte((seed*31 + int64(j)*17 + 7) % 256)
	}
	return CborVal{
		Kind: KindMap,
		Entries: []CborEntry{
			{Key: CborVal{Kind: KindText, Text: "spanId"}, Value: CborVal{Kind: KindUint, IntVal: 10000 + seed*37}},
			{Key: CborVal{Kind: KindText, Text: "skew"}, Value: CborVal{Kind: KindNint, IntVal: -1 - ((seed * 89) % 4096)}},
			{Key: CborVal{Kind: KindText, Text: "op"}, Value: CborVal{Kind: KindText, Text: ops[seed%5]}},
			{Key: CborVal{Kind: KindText, Text: "ok"}, Value: CborVal{Kind: KindBool, BoolVal: seed%7 != 0}},
			{Key: CborVal{Kind: KindText, Text: "payload"}, Value: CborVal{Kind: KindBytes, Bytes: payload}},
			{
				Key: CborVal{Kind: KindText, Text: "attrs"},
				Value: CborVal{
					Kind: KindMap,
					Entries: []CborEntry{
						{Key: CborVal{Kind: KindText, Text: "code"}, Value: CborVal{Kind: KindUint, IntVal: 200 + (seed%5)*100}},
						{Key: CborVal{Kind: KindText, Text: "retry"}, Value: CborVal{Kind: KindUint, IntVal: seed % 4}},
						{
							Key: CborVal{Kind: KindText, Text: "hist"},
							Value: CborVal{
								Kind: KindArray,
								Items: []CborVal{
									{Kind: KindUint, IntVal: seed % 23},
									{Kind: KindNint, IntVal: -1 - (seed % 100)},
									{Kind: KindUint, IntVal: 500 + seed%2000},
								},
							},
						},
					},
				},
			},
		},
	}
}

func makeDoc(i int64) CborVal {
	blobLen := int(8 + (i % 16))
	blob := make([]byte, blobLen)
	for j := 0; j < blobLen; j++ {
		blob[j] = byte((i*31 + int64(j)*17 + 7) % 256)
	}
	svc := services[i%int64(len(services))]
	reg := regions[(i*3)%int64(len(regions))]
	negDelta := -1 - ((i*131 + 19) % 70000)
	negSmall := -1 - (i % 24)
	ts := 1700000000000 + i*1000
	var note CborVal
	if i%5 == 0 {
		note = CborVal{Kind: KindNull}
	} else {
		note = CborVal{Kind: KindText, Text: "evt-" + strconv.FormatInt(i, 10) + "-" + svc}
	}
	meta := CborVal{
		Kind: KindMap,
		Entries: []CborEntry{
			{Key: CborVal{Kind: KindText, Text: "region"}, Value: CborVal{Kind: KindText, Text: reg}},
			{Key: CborVal{Kind: KindText, Text: "retries"}, Value: CborVal{Kind: KindUint, IntVal: i % 7}},
			{
				Key: CborVal{Kind: KindText, Text: "flags"},
				Value: CborVal{
					Kind: KindArray,
					Items: []CborVal{
						{Kind: KindUint, IntVal: i % 256},
						{Kind: KindNint, IntVal: -1 - (i % 300)},
						{Kind: KindBool, BoolVal: i%2 == 0},
					},
				},
			},
		},
	}
	readings := CborVal{
		Kind: KindArray,
		Items: []CborVal{
			{Kind: KindUint, IntVal: i % 24},
			{Kind: KindUint, IntVal: 1000 + (i*97)%60000},
			{Kind: KindNint, IntVal: negSmall},
			{Kind: KindNint, IntVal: negDelta},
			{Kind: KindBool, BoolVal: i%3 != 0},
			{Kind: KindText, Text: "tag:" + strconv.FormatInt(i%41, 10)},
		},
	}
	spans := make([]CborVal, 8)
	for j := int64(0); j < 8; j++ {
		spans[j] = makeSpan(i, j)
	}
	return CborVal{
		Kind: KindMap,
		Entries: []CborEntry{
			{Key: CborVal{Kind: KindText, Text: "id"}, Value: CborVal{Kind: KindUint, IntVal: 100000 + i*7919}},
			{Key: CborVal{Kind: KindText, Text: "ts"}, Value: CborVal{Kind: KindUint, IntVal: ts}},
			{Key: CborVal{Kind: KindText, Text: "delta"}, Value: CborVal{Kind: KindNint, IntVal: negDelta}},
			{Key: CborVal{Kind: KindText, Text: "service"}, Value: CborVal{Kind: KindText, Text: svc}},
			{Key: CborVal{Kind: KindText, Text: "ok"}, Value: CborVal{Kind: KindBool, BoolVal: i%4 != 0}},
			{Key: CborVal{Kind: KindText, Text: "note"}, Value: note},
			{Key: CborVal{Kind: KindText, Text: "blob"}, Value: CborVal{Kind: KindBytes, Bytes: blob}},
			{Key: CborVal{Kind: KindText, Text: "readings"}, Value: readings},
			{Key: CborVal{Kind: KindText, Text: "meta"}, Value: meta},
			{Key: CborVal{Kind: KindText, Text: "spans"}, Value: CborVal{Kind: KindArray, Items: spans}},
		},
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
	var encodedBytes int64
	var matched int64
	var stats DocStats
	checksum := uint32(2166136261)
	wireBuf := make([]byte, 0, 512)

	for i := int64(0); i < 2500; i++ {
		doc := makeDoc(i)
		wire := appendCbor(wireBuf[:0], &doc)
		checksum = fnvUpdate(wire, checksum)
		encodedBytes += int64(len(wire))
		dec, err := decodeCbor(wire)
		if err == ErrNone {
			if cborEqual(&doc, &dec) {
				matched++
			}
			walkStats(&dec, &stats)
		}
	}

	_, e1 := decodeCbor([]byte{26, 0, 1})
	_, e2 := decodeCbor([]byte{98, 255, 254})
	_, e3 := decodeCbor([]byte{255})
	fmt.Fprintf(os.Stdout, "docs=2500 encodedBytes=%d nodes=%d matched=%d uintSum=%d nintSum=%d byteCount=%d checksum=%d errs=%s,%s,%s\n",
		encodedBytes, stats.nodes, matched, stats.uintSum, stats.nintSum, stats.byteCount, checksum, e1, e2, e3)
}
