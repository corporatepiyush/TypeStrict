package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"strconv"
	"unicode/utf8"
)

type Kind uint8

const (
	KindNull Kind = iota
	KindFalse
	KindTrue
	KindNum
	KindStr    // Data = off<<32 | len in doc.strBuf
	KindRawStr // Data = off<<32 | len in doc.src
	KindArr    // Data = start<<32 | count in doc.items
	KindObj    // Data = start<<32 | count in doc.fields
)

// Value is a compact 16-byte pointer-free JSON AST node.
type Value struct {
	Data uint64
	Kind Kind
}

// Field is a compact 16-byte pointer-free JSON object field.
type Field struct {
	NameOff uint32
	NameLen uint32
	Val     int32
	NameRaw bool
}

// Doc holds a complete parsed or constructed JSON document in flat pointer-free arenas.
type Doc struct {
	src    []byte
	values []Value
	items  []int32
	fields []Field
	strBuf []byte
	root   int32
}

type ParseError struct {
	At   int
	What string
}

func (d *Doc) addVal(v Value) int32 {
	id := int32(len(d.values))
	d.values = append(d.values, v)
	return id
}

func (d *Doc) addNull() int32 {
	return d.addVal(Value{Kind: KindNull})
}

func (d *Doc) addBool(b bool) int32 {
	if b {
		return d.addVal(Value{Kind: KindTrue})
	}
	return d.addVal(Value{Kind: KindFalse})
}

func (d *Doc) addNum(n float64) int32 {
	return d.addVal(Value{Kind: KindNum, Data: math.Float64bits(n)})
}

func (d *Doc) addStrBytes(b []byte) int32 {
	off := uint32(len(d.strBuf))
	d.strBuf = append(d.strBuf, b...)
	return d.addVal(Value{Kind: KindStr, Data: uint64(off)<<32 | uint64(len(b))})
}

func (d *Doc) addStr(s string) int32 {
	off := uint32(len(d.strBuf))
	d.strBuf = append(d.strBuf, s...)
	return d.addVal(Value{Kind: KindStr, Data: uint64(off)<<32 | uint64(len(s))})
}

func (d *Doc) internName(s string) (uint32, uint32) {
	off := uint32(len(d.strBuf))
	d.strBuf = append(d.strBuf, s...)
	return off, uint32(len(s))
}

func (d *Doc) addArr(items []int32) int32 {
	start := uint32(len(d.items))
	d.items = append(d.items, items...)
	return d.addVal(Value{Kind: KindArr, Data: uint64(start)<<32 | uint64(len(items))})
}

func (d *Doc) addObj(fields []Field) int32 {
	start := uint32(len(d.fields))
	d.fields = append(d.fields, fields...)
	return d.addVal(Value{Kind: KindObj, Data: uint64(start)<<32 | uint64(len(fields))})
}

func (d *Doc) strSlice(v Value) []byte {
	off := uint32(v.Data >> 32)
	ln := uint32(v.Data)
	if v.Kind == KindRawStr {
		return d.src[off : off+ln]
	}
	return d.strBuf[off : off+ln]
}

func (d *Doc) fieldName(f Field) []byte {
	if f.NameRaw {
		return d.src[f.NameOff : f.NameOff+f.NameLen]
	}
	return d.strBuf[f.NameOff : f.NameOff+f.NameLen]
}

var (
	isSpace     [256]bool
	needsEscape [256]bool
	hexVal      [256]int8
	simpleEsc   [256]byte
	pow10Table  = [...]float64{
		1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7,
		1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15,
		1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
	}
)

func init() {
	isSpace[' '] = true
	isSpace['\n'] = true
	isSpace['\t'] = true
	isSpace['\r'] = true

	for i := 0; i < 32; i++ {
		needsEscape[i] = true
	}
	needsEscape['"'] = true
	needsEscape['\\'] = true

	for i := range hexVal {
		hexVal[i] = -1
	}
	for c := '0'; c <= '9'; c++ {
		hexVal[c] = int8(c - '0')
	}
	for c := 'a'; c <= 'f'; c++ {
		hexVal[c] = int8(c - 'a' + 10)
	}
	for c := 'A'; c <= 'F'; c++ {
		hexVal[c] = int8(c - 'A' + 10)
	}

	simpleEsc['"'] = '"'
	simpleEsc['\\'] = '\\'
	simpleEsc['/'] = '/'
	simpleEsc['n'] = '\n'
	simpleEsc['t'] = '\t'
	simpleEsc['r'] = '\r'
	simpleEsc['b'] = '\b'
	simpleEsc['f'] = '\f'
}

const maxDepth = 512

type parser struct {
	data         []byte
	pos          int
	doc          *Doc
	itemScratch  []int32
	fieldScratch []Field
	err          ParseError
	hasErr       bool
}

func (p *parser) fail(at int, what string) {
	p.err = ParseError{At: at, What: what}
	p.hasErr = true
}

func (p *parser) skipSpace() {
	data := p.data
	i := p.pos
	n := len(data)
	for i < n && isSpace[data[i]] {
		i++
	}
	p.pos = i
}

func hex4(data []byte, at int) int {
	if at+4 > len(data) {
		return -1
	}
	d0 := hexVal[data[at]]
	d1 := hexVal[data[at+1]]
	d2 := hexVal[data[at+2]]
	d3 := hexVal[data[at+3]]
	if (d0 | d1 | d2 | d3) < 0 {
		return -1
	}
	return int(d0)<<12 | int(d1)<<8 | int(d2)<<4 | int(d3)
}

func (p *parser) parseString() (off, ln uint32, raw bool) {
	data := p.data
	n := len(data)
	i := p.pos + 1 // skip opening '"'
	from := i
	nonASCII := false

	// Fast path: scan until '"' or '\\' or control char.
	for i < n {
		c := data[i]
		if c == '"' {
			if nonASCII && !utf8.Valid(data[from:i]) {
				p.fail(from, "not UTF-8")
				return 0, 0, false
			}
			p.pos = i + 1
			return uint32(from), uint32(i - from), true
		}
		if c == '\\' {
			break
		}
		if c < 32 {
			p.fail(i, "a control character in a string")
			return 0, 0, false
		}
		if c >= 0x80 {
			nonASCII = true
		}
		i++
	}
	if i >= n {
		p.fail(n, "the string does not end")
		return 0, 0, false
	}

	// Slow path: string contains escape sequences.
	doc := p.doc
	bufStart := len(doc.strBuf)
	segStart := from
	for {
		if i >= n {
			p.fail(n, "the string does not end")
			return 0, 0, false
		}
		c := data[i]
		if c == '"' {
			if i > segStart {
				doc.strBuf = append(doc.strBuf, data[segStart:i]...)
			}
			if nonASCII && !utf8.Valid(doc.strBuf[bufStart:]) {
				p.fail(segStart, "not UTF-8")
				return 0, 0, false
			}
			p.pos = i + 1
			return uint32(bufStart), uint32(len(doc.strBuf) - bufStart), false
		}
		if c == '\\' {
			if i > segStart {
				doc.strBuf = append(doc.strBuf, data[segStart:i]...)
			}
			if i+1 >= n {
				p.fail(i, "no such escape")
				return 0, 0, false
			}
			e := data[i+1]
			if e == 'u' {
				code := hex4(data, i+2)
				if code < 0 {
					p.fail(i, "a bad \\u escape")
					return 0, 0, false
				}
				var r rune
				if code >= 0xd800 && code < 0xdc00 {
					if i+7 >= n || data[i+6] != '\\' || data[i+7] != 'u' {
						p.fail(i, "a bad \\u escape")
						return 0, 0, false
					}
					low := hex4(data, i+8)
					if low < 0xdc00 || low >= 0xe000 {
						p.fail(i, "a bad \\u escape")
						return 0, 0, false
					}
					r = rune(((code - 0xd800) << 10) + (low - 0xdc00) + 0x10000)
					i += 12
				} else {
					r = rune(code)
					i += 6
				}
				doc.strBuf = utf8.AppendRune(doc.strBuf, r)
				segStart = i
				continue
			}
			rep := simpleEsc[e]
			if rep == 0 {
				p.fail(i, "no such escape")
				return 0, 0, false
			}
			doc.strBuf = append(doc.strBuf, rep)
			i += 2
			segStart = i
			continue
		}
		if c < 32 {
			p.fail(i, "a control character in a string")
			return 0, 0, false
		}
		if c >= 0x80 {
			nonASCII = true
		}
		i++
	}
}

func (p *parser) parseNumber() int32 {
	data := p.data
	n := len(data)
	start := p.pos
	i := start

	neg := false
	if i < n && data[i] == '-' {
		neg = true
		i++
	}
	if i >= n {
		p.fail(start, "not a value")
		return -1
	}

	var mant uint64
	digits := 0
	if data[i] == '0' {
		i++
		digits = 1
	} else if data[i] >= '1' && data[i] <= '9' {
		for i < n && data[i] >= '0' && data[i] <= '9' {
			if digits < 16 {
				mant = mant*10 + uint64(data[i]-'0')
			}
			digits++
			i++
		}
	} else {
		p.fail(start, "not a value")
		return -1
	}

	fracDigits := 0
	if i < n && data[i] == '.' {
		i++
		if i >= n || data[i] < '0' || data[i] > '9' {
			p.fail(start, "not a value")
			return -1
		}
		for i < n && data[i] >= '0' && data[i] <= '9' {
			if digits < 16 {
				mant = mant*10 + uint64(data[i]-'0')
			}
			digits++
			fracDigits++
			i++
		}
	}

	hasExp := false
	if i < n && (data[i] == 'e' || data[i] == 'E') {
		hasExp = true
		i++
		if i < n && (data[i] == '+' || data[i] == '-') {
			i++
		}
		if i >= n || data[i] < '0' || data[i] > '9' {
			p.fail(start, "not a value")
			return -1
		}
		for i < n && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	}

	p.pos = i

	// Exact IEEE-754 fast path for <= 15 significant digits without exponent.
	if !hasExp && digits <= 15 && fracDigits < len(pow10Table) {
		f := float64(mant)
		if fracDigits > 0 {
			f /= pow10Table[fracDigits]
		}
		if neg {
			f = -f
		}
		return p.doc.addNum(f)
	}

	f, err := strconv.ParseFloat(string(data[start:i]), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		p.fail(start, "not a value")
		return -1
	}
	return p.doc.addNum(f)
}

func (p *parser) parseValue(depth int) int32 {
	p.skipSpace()
	data := p.data
	n := len(data)
	i := p.pos
	if i >= n {
		p.fail(i, "not a value")
		return -1
	}

	switch data[i] {
	case '"':
		off, ln, raw := p.parseString()
		if p.hasErr {
			return -1
		}
		kind := KindStr
		if raw {
			kind = KindRawStr
		}
		return p.doc.addVal(Value{Kind: kind, Data: uint64(off)<<32 | uint64(ln)})

	case '[':
		if depth == maxDepth {
			p.fail(i, "nested too deeply")
			return -1
		}
		p.pos = i + 1
		p.skipSpace()
		if p.pos < n && data[p.pos] == ']' {
			p.pos++
			return p.doc.addVal(Value{Kind: KindArr})
		}
		base := len(p.itemScratch)
		for {
			valIdx := p.parseValue(depth + 1)
			if p.hasErr {
				return -1
			}
			p.itemScratch = append(p.itemScratch, valIdx)
			p.skipSpace()
			if p.pos < n && data[p.pos] == ',' {
				p.pos++
				continue
			}
			if p.pos < n && data[p.pos] == ']' {
				p.pos++
				id := p.doc.addArr(p.itemScratch[base:])
				p.itemScratch = p.itemScratch[:base]
				return id
			}
			p.fail(p.pos, "expected , or ]")
			return -1
		}

	case '{':
		if depth == maxDepth {
			p.fail(i, "nested too deeply")
			return -1
		}
		p.pos = i + 1
		p.skipSpace()
		if p.pos < n && data[p.pos] == '}' {
			p.pos++
			return p.doc.addVal(Value{Kind: KindObj})
		}
		base := len(p.fieldScratch)
		for {
			p.skipSpace()
			if p.pos >= n || data[p.pos] != '"' {
				p.fail(p.pos, "expected a name")
				return -1
			}
			nameOff, nameLen, nameRaw := p.parseString()
			if p.hasErr {
				return -1
			}
			p.skipSpace()
			if p.pos >= n || data[p.pos] != ':' {
				p.fail(p.pos, "expected :")
				return -1
			}
			p.pos++
			valIdx := p.parseValue(depth + 1)
			if p.hasErr {
				return -1
			}
			p.fieldScratch = append(p.fieldScratch, Field{
				NameOff: nameOff,
				NameLen: nameLen,
				Val:     valIdx,
				NameRaw: nameRaw,
			})
			p.skipSpace()
			if p.pos < n && data[p.pos] == ',' {
				p.pos++
				continue
			}
			if p.pos < n && data[p.pos] == '}' {
				p.pos++
				id := p.doc.addObj(p.fieldScratch[base:])
				p.fieldScratch = p.fieldScratch[:base]
				return id
			}
			p.fail(p.pos, "expected , or }")
			return -1
		}

	case 't':
		if i+4 <= n && data[i+1] == 'r' && data[i+2] == 'u' && data[i+3] == 'e' {
			p.pos = i + 4
			return p.doc.addVal(Value{Kind: KindTrue})
		}
		p.fail(i, "not a value")
		return -1

	case 'f':
		if i+5 <= n && data[i+1] == 'a' && data[i+2] == 'l' && data[i+3] == 's' && data[i+4] == 'e' {
			p.pos = i + 5
			return p.doc.addVal(Value{Kind: KindFalse})
		}
		p.fail(i, "not a value")
		return -1

	case 'n':
		if i+4 <= n && data[i+1] == 'u' && data[i+2] == 'l' && data[i+3] == 'l' {
			p.pos = i + 4
			return p.doc.addVal(Value{Kind: KindNull})
		}
		p.fail(i, "not a value")
		return -1

	default:
		return p.parseNumber()
	}
}

func parse(data []byte) (*Doc, *ParseError) {
	estVals := len(data) / 11
	if estVals < 4 {
		estVals = 4
	}
	estItems := estVals / 3
	estFields := estVals / 2
	estStr := len(data) / 4
	if len(data) < 64 {
		estItems = 4
		estFields = 4
		estStr = 32
	}
	doc := &Doc{
		src:    data,
		values: make([]Value, 0, estVals),
		items:  make([]int32, 0, estItems),
		fields: make([]Field, 0, estFields),
		strBuf: make([]byte, 0, estStr),
	}
	p := parser{
		data:         data,
		doc:          doc,
		itemScratch:  make([]int32, 0, 64),
		fieldScratch: make([]Field, 0, 64),
	}
	root := p.parseValue(0)
	if p.hasErr {
		e := p.err
		return nil, &e
	}
	p.skipSpace()
	if p.pos != len(data) {
		return nil, &ParseError{At: p.pos, What: "something follows the value"}
	}
	doc.root = root
	return doc, nil
}

const hexDigits = "0123456789abcdef"

func appendQuoted(dst, s []byte) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !needsEscape[c] {
			continue
		}
		if i > start {
			dst = append(dst, s[start:i]...)
		}
		switch c {
		case '"':
			dst = append(dst, '\\', '"')
		case '\\':
			dst = append(dst, '\\', '\\')
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\t':
			dst = append(dst, '\\', 't')
		case '\r':
			dst = append(dst, '\\', 'r')
		default:
			dst = append(dst, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0x0f])
		}
		start = i + 1
	}
	if start < len(s) {
		dst = append(dst, s[start:]...)
	}
	return append(dst, '"')
}

func appendNumber(dst []byte, v float64) []byte {
	iv := int64(v)
	if float64(iv) == v && (iv != 0 || !math.Signbit(v)) && iv > -1e15 && iv < 1e15 {
		if iv >= 0 && iv < 100 {
			if iv < 10 {
				return append(dst, byte('0'+iv))
			}
			return append(dst, byte('0'+iv/10), byte('0'+iv%10))
		}
		return strconv.AppendInt(dst, iv, 10)
	}
	size := math.Abs(v)
	if size != 0 && (size < 1e-6 || size >= 1e21) {
		start := len(dst)
		dst = strconv.AppendFloat(dst, v, 'e', -1, 64)
		// Match JS/TypeStrict exponent formatting: e+0 -> e+, e-0 -> e-
		for i := start; i+2 < len(dst); i++ {
			if dst[i] == 'e' && (dst[i+1] == '+' || dst[i+1] == '-') && dst[i+2] == '0' {
				dst = append(dst[:i+2], dst[i+3:]...)
				break
			}
		}
		return dst
	}
	return strconv.AppendFloat(dst, v, 'f', -1, 64)
}

func appendValue(dst []byte, doc *Doc, idx int32) []byte {
	v := doc.values[idx]
	switch v.Kind {
	case KindNull:
		return append(dst, "null"...)
	case KindFalse:
		return append(dst, "false"...)
	case KindTrue:
		return append(dst, "true"...)
	case KindNum:
		return appendNumber(dst, math.Float64frombits(v.Data))
	case KindStr, KindRawStr:
		return appendQuoted(dst, doc.strSlice(v))
	case KindArr:
		start := uint32(v.Data >> 32)
		ln := uint32(v.Data)
		dst = append(dst, '[')
		items := doc.items[start : start+ln]
		for i, child := range items {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendValue(dst, doc, child)
		}
		return append(dst, ']')
	case KindObj:
		start := uint32(v.Data >> 32)
		ln := uint32(v.Data)
		dst = append(dst, '{')
		fields := doc.fields[start : start+ln]
		for i, f := range fields {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendQuoted(dst, doc.fieldName(f))
			dst = append(dst, ':')
			dst = appendValue(dst, doc, f.Val)
		}
		return append(dst, '}')
	}
	return dst
}

func write(doc *Doc) []byte {
	est := len(doc.values) * 12
	if est < 64 {
		est = 64
	}
	return appendValue(make([]byte, 0, est), doc, doc.root)
}

func buildDocument(n int) *Doc {
	doc := &Doc{
		values: make([]Value, 0, n*12+1),
		items:  make([]int32, 0, n*4),
		fields: make([]Field, 0, n*8),
		strBuf: make([]byte, 0, n*48),
	}

	kIDOff, kIDLen := doc.internName("id")
	kNameOff, kNameLen := doc.internName("name")
	kActiveOff, kActiveLen := doc.internName("active")
	kScoreOff, kScoreLen := doc.internName("score")
	kTagsOff, kTagsLen := doc.internName("tags")
	kOwnerOff, kOwnerLen := doc.internName("owner")
	kTeamOff, kTeamLen := doc.internName("team")
	kSinceOff, kSinceLen := doc.internName("since")

	alphaOff, alphaLen := doc.internName("alpha")
	betaOff, betaLen := doc.internName("beta\\gamma")
	alphaVal := Value{Kind: KindStr, Data: uint64(alphaOff)<<32 | uint64(alphaLen)}
	betaVal := Value{Kind: KindStr, Data: uint64(betaOff)<<32 | uint64(betaLen)}

	var teamOffs [17]uint32
	var teamLens [17]uint32
	for k := 0; k < 17; k++ {
		teamOffs[k], teamLens[k] = doc.internName("t" + strconv.Itoa(k))
	}

	rootItems := make([]int32, n)
	var nameTmp [64]byte
	var tagItems [3]int32
	var ownerFields [2]Field
	var recFields [6]Field

	for i := 0; i < n; i++ {
		idVal := doc.addNum(float64(i))

		buf := append(nameTmp[:0], "item \""...)
		buf = strconv.AppendInt(buf, int64(i), 10)
		buf = append(buf, "\"\n\tcafé"...)
		nameVal := doc.addStrBytes(buf)

		activeVal := doc.addBool(i%3 == 0)
		scoreVal := doc.addNum(float64(i%1000) / 4.0)

		tagItems[0] = doc.addVal(alphaVal)
		tagItems[1] = doc.addVal(betaVal)
		tagItems[2] = doc.addNum(float64(i % 97))
		tagsVal := doc.addArr(tagItems[:])

		t := i % 17
		teamVal := doc.addVal(Value{Kind: KindStr, Data: uint64(teamOffs[t])<<32 | uint64(teamLens[t])})
		sinceVal := doc.addNull()
		ownerFields[0] = Field{NameOff: kTeamOff, NameLen: kTeamLen, Val: teamVal}
		ownerFields[1] = Field{NameOff: kSinceOff, NameLen: kSinceLen, Val: sinceVal}
		ownerVal := doc.addObj(ownerFields[:])

		recFields[0] = Field{NameOff: kIDOff, NameLen: kIDLen, Val: idVal}
		recFields[1] = Field{NameOff: kNameOff, NameLen: kNameLen, Val: nameVal}
		recFields[2] = Field{NameOff: kActiveOff, NameLen: kActiveLen, Val: activeVal}
		recFields[3] = Field{NameOff: kScoreOff, NameLen: kScoreLen, Val: scoreVal}
		recFields[4] = Field{NameOff: kTagsOff, NameLen: kTagsLen, Val: tagsVal}
		recFields[5] = Field{NameOff: kOwnerOff, NameLen: kOwnerLen, Val: ownerVal}
		rootItems[i] = doc.addObj(recFields[:])
	}

	doc.root = doc.addArr(rootItems)
	return doc
}

type Stats struct {
	values  int
	sum     float64
	letters int
}

func countRunes(b []byte) int {
	n := 0
	for _, c := range b {
		if (c & 0xc0) != 0x80 {
			n++
		}
	}
	return n
}

func walkStats(s *Stats, doc *Doc, idx int32) {
	s.values++
	v := doc.values[idx]
	switch v.Kind {
	case KindNum:
		s.sum += math.Float64frombits(v.Data)
	case KindStr, KindRawStr:
		s.letters += countRunes(doc.strSlice(v))
	case KindArr:
		start := uint32(v.Data >> 32)
		ln := uint32(v.Data)
		for _, child := range doc.items[start : start+ln] {
			walkStats(s, doc, child)
		}
	case KindObj:
		start := uint32(v.Data >> 32)
		ln := uint32(v.Data)
		for _, f := range doc.fields[start : start+ln] {
			walkStats(s, doc, f.Val)
		}
	}
}

func runTrial(source string) string {
	doc, err := parse([]byte(source))
	if err != nil {
		return fmt.Sprintf("at %d: %s", err.At, err.What)
	}
	return "ok " + string(write(doc))
}

func main() {
	data := write(buildDocument(8000))
	var last string
	for r := 0; r < 5; r++ {
		doc, err := parse(data)
		if err != nil {
			last = fmt.Sprintf("error at %d: %s", err.At, err.What)
			break
		}
		var s Stats
		walkStats(&s, doc, doc.root)
		again := write(doc)
		last = fmt.Sprintf("values=%d sum=%.2f letters=%d same=%t", s.values, s.sum, s.letters, bytes.Equal(again, data))
	}

	trials := []string{
		` { "a" : [ 1 , 2.5 , -3e2 , true , false , null ] } `,
		`"\u00e9\ud83d\ude00\n\/"`,
		`[]`,
		`{}`,
		`[1,]`,
		`{"a" 1}`,
		`{a:1}`,
		`"open`,
		`[1 2]`,
		`tru`,
		`1 2`,
		`"\x"`,
		`"\ud800"`,
	}

	out := make([]byte, 0, 512)
	out = fmt.Appendf(out, "bytes=%d %s", len(data), last)
	for _, t := range trials {
		out = append(out, '\n')
		out = append(out, runTrial(t)...)
	}
	out = append(out, '\n')
	_, _ = os.Stdout.Write(out)
}
