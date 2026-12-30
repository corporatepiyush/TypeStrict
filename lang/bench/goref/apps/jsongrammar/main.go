package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"strconv"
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

type Value struct {
	Data uint64
	Kind Kind
}

type Field struct {
	NameOff uint32
	NameLen uint32
	Val     int32
	NameRaw bool
}

type Doc struct {
	src    []byte
	values []Value
	items  []int32
	fields []Field
	strBuf []byte
	root   int32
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

// ---- Tokenizer ----

type TokKind uint8

const (
	TokText TokKind = iota + 1
	TokNumber
	TokYes
	TokNo
	TokNothing
	TokOpen
	TokClose
	TokBrace
	TokUnbrace
	TokComma
	TokColon
)

// Token is a compact 12-byte pointer-free lexical token.
type Token struct {
	Start uint32
	End   uint32
	Kind  TokKind
}

type GrammarError struct {
	Line   int
	Column int
}

var (
	isSpace     [256]bool
	needsEscape [256]bool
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
}

func lineCol(src []byte, pos int) GrammarError {
	line, col := 1, 1
	if pos > len(src) {
		pos = len(src)
	}
	for i := 0; i < pos; i++ {
		if src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return GrammarError{Line: line, Column: col}
}

func tokenize(src []byte) ([]Token, *GrammarError) {
	n := len(src)
	est := n / 5
	if est < 16 {
		est = 16
	}
	tokens := make([]Token, 0, est)
	i := 0
	for i < n {
		c := src[i]
		if isSpace[c] {
			i++
			for i < n && isSpace[src[i]] {
				i++
			}
			continue
		}
		switch c {
		case '{':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokBrace})
			i++
		case '}':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokUnbrace})
			i++
		case '[':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokOpen})
			i++
		case ']':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokClose})
			i++
		case ',':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokComma})
			i++
		case ':':
			tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 1), Kind: TokColon})
			i++
		case '"':
			start := i
			i++
			closed := false
			for i < n {
				b := src[i]
				if b == '"' {
					i++
					closed = true
					break
				}
				if b == '\\' {
					i += 2
					continue
				}
				i++
			}
			if !closed {
				err := lineCol(src, start)
				return nil, &err
			}
			tokens = append(tokens, Token{Start: uint32(start), End: uint32(i), Kind: TokText})
		case 't':
			if i+4 <= n && src[i+1] == 'r' && src[i+2] == 'u' && src[i+3] == 'e' {
				tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 4), Kind: TokYes})
				i += 4
			} else {
				err := lineCol(src, i)
				return nil, &err
			}
		case 'f':
			if i+5 <= n && src[i+1] == 'a' && src[i+2] == 'l' && src[i+3] == 's' && src[i+4] == 'e' {
				tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 5), Kind: TokNo})
				i += 5
			} else {
				err := lineCol(src, i)
				return nil, &err
			}
		case 'n':
			if i+4 <= n && src[i+1] == 'u' && src[i+2] == 'l' && src[i+3] == 'l' {
				tokens = append(tokens, Token{Start: uint32(i), End: uint32(i + 4), Kind: TokNothing})
				i += 4
			} else {
				err := lineCol(src, i)
				return nil, &err
			}
		default:
			// number: -?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?
			start := i
			if src[i] == '-' {
				i++
				if i >= n {
					err := lineCol(src, start)
					return nil, &err
				}
			}
			if src[i] == '0' {
				i++
			} else if src[i] >= '1' && src[i] <= '9' {
				i++
				for i < n && src[i] >= '0' && src[i] <= '9' {
					i++
				}
			} else {
				err := lineCol(src, start)
				return nil, &err
			}
			if i < n && src[i] == '.' {
				if i+1 >= n || src[i+1] < '0' || src[i+1] > '9' {
					err := lineCol(src, start)
					return nil, &err
				}
				i += 2
				for i < n && src[i] >= '0' && src[i] <= '9' {
					i++
				}
			}
			if i < n && (src[i] == 'e' || src[i] == 'E') {
				j := i + 1
				if j < n && (src[j] == '+' || src[j] == '-') {
					j++
				}
				if j >= n || src[j] < '0' || src[j] > '9' {
					err := lineCol(src, start)
					return nil, &err
				}
				i = j + 1
				for i < n && src[i] >= '0' && src[i] <= '9' {
					i++
				}
			}
			tokens = append(tokens, Token{Start: uint32(start), End: uint32(i), Kind: TokNumber})
		}
	}
	return tokens, nil
}

// ---- Recursive-descent token parser ----

type grammarParser struct {
	src          []byte
	tokens       []Token
	pos          int
	doc          *Doc
	itemScratch  []int32
	fieldScratch []Field
	errOffset    int
	hasErr       bool
}

func (p *grammarParser) failAtTok() {
	if p.pos < len(p.tokens) {
		p.errOffset = int(p.tokens[p.pos].Start)
	} else {
		p.errOffset = len(p.src)
	}
	p.hasErr = true
}

func (p *grammarParser) unquote(tok Token) (off, ln uint32, raw bool) {
	inner := p.src[tok.Start+1 : tok.End-1]
	bs := bytes.IndexByte(inner, '\\')
	if bs < 0 {
		return tok.Start + 1, uint32(len(inner)), true
	}
	doc := p.doc
	bufStart := len(doc.strBuf)
	segStart := 0
	for i := bs; i < len(inner); {
		if i > segStart {
			doc.strBuf = append(doc.strBuf, inner[segStart:i]...)
		}
		if i+1 < len(inner) {
			switch inner[i+1] {
			case 'n':
				doc.strBuf = append(doc.strBuf, '\n')
			case 't':
				doc.strBuf = append(doc.strBuf, '\t')
			case '"':
				doc.strBuf = append(doc.strBuf, '"')
			case '\\':
				doc.strBuf = append(doc.strBuf, '\\')
			default:
				doc.strBuf = append(doc.strBuf, '\\', inner[i+1])
			}
			i += 2
			segStart = i
		} else {
			doc.strBuf = append(doc.strBuf, '\\')
			i++
			segStart = i
		}
		next := bytes.IndexByte(inner[i:], '\\')
		if next < 0 {
			break
		}
		i += next
	}
	if segStart < len(inner) {
		doc.strBuf = append(doc.strBuf, inner[segStart:]...)
	}
	return uint32(bufStart), uint32(len(doc.strBuf) - bufStart), false
}

func parseNumberToken(b []byte) float64 {
	i := 0
	n := len(b)
	neg := false
	if i < n && b[i] == '-' {
		neg = true
		i++
	}
	var mant uint64
	digits := 0
	for i < n && b[i] >= '0' && b[i] <= '9' {
		if digits < 16 {
			mant = mant*10 + uint64(b[i]-'0')
		}
		digits++
		i++
	}
	fracDigits := 0
	if i < n && b[i] == '.' {
		i++
		for i < n && b[i] >= '0' && b[i] <= '9' {
			if digits < 16 {
				mant = mant*10 + uint64(b[i]-'0')
			}
			digits++
			fracDigits++
			i++
		}
	}
	if i == n && digits <= 15 && fracDigits < len(pow10Table) {
		f := float64(mant)
		if fracDigits > 0 {
			f /= pow10Table[fracDigits]
		}
		if neg {
			f = -f
		}
		return f
	}
	f, err := strconv.ParseFloat(string(b), 64)
	if err != nil {
		return 0.0
	}
	return f
}

func (p *grammarParser) parseJSON() int32 {
	if p.pos >= len(p.tokens) {
		p.failAtTok()
		return -1
	}
	tok := p.tokens[p.pos]
	p.pos++
	switch tok.Kind {
	case TokText:
		off, ln, raw := p.unquote(tok)
		kind := KindStr
		if raw {
			kind = KindRawStr
		}
		return p.doc.addVal(Value{Kind: kind, Data: uint64(off)<<32 | uint64(ln)})
	case TokNumber:
		return p.doc.addNum(parseNumberToken(p.src[tok.Start:tok.End]))
	case TokYes:
		return p.doc.addVal(Value{Kind: KindTrue})
	case TokNo:
		return p.doc.addVal(Value{Kind: KindFalse})
	case TokNothing:
		return p.doc.addVal(Value{Kind: KindNull})
	case TokOpen:
		if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokClose {
			p.pos++
			return p.doc.addVal(Value{Kind: KindArr})
		}
		base := len(p.itemScratch)
		for {
			valIdx := p.parseJSON()
			if p.hasErr {
				return -1
			}
			p.itemScratch = append(p.itemScratch, valIdx)
			if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokComma {
				p.pos++
				continue
			}
			if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokClose {
				p.pos++
				id := p.doc.addArr(p.itemScratch[base:])
				p.itemScratch = p.itemScratch[:base]
				return id
			}
			p.failAtTok()
			return -1
		}
	case TokBrace:
		if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokUnbrace {
			p.pos++
			return p.doc.addVal(Value{Kind: KindObj})
		}
		base := len(p.fieldScratch)
		for {
			if p.pos >= len(p.tokens) || p.tokens[p.pos].Kind != TokText {
				p.failAtTok()
				return -1
			}
			keyTok := p.tokens[p.pos]
			p.pos++
			if p.pos >= len(p.tokens) || p.tokens[p.pos].Kind != TokColon {
				p.failAtTok()
				return -1
			}
			p.pos++
			nameOff, nameLen, nameRaw := p.unquote(keyTok)
			valIdx := p.parseJSON()
			if p.hasErr {
				return -1
			}
			p.fieldScratch = append(p.fieldScratch, Field{
				NameOff: nameOff,
				NameLen: nameLen,
				Val:     valIdx,
				NameRaw: nameRaw,
			})
			if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokComma {
				p.pos++
				continue
			}
			if p.pos < len(p.tokens) && p.tokens[p.pos].Kind == TokUnbrace {
				p.pos++
				id := p.doc.addObj(p.fieldScratch[base:])
				p.fieldScratch = p.fieldScratch[:base]
				return id
			}
			p.failAtTok()
			return -1
		}
	default:
		p.pos--
		p.failAtTok()
		return -1
	}
}

func parseWithGrammar(src []byte) (*Doc, *GrammarError) {
	tokens, lexErr := tokenize(src)
	if lexErr != nil {
		return nil, lexErr
	}
	estVals := len(tokens) / 3
	if estVals < 4 {
		estVals = 4
	}
	doc := &Doc{
		src:    src,
		values: make([]Value, 0, estVals),
		items:  make([]int32, 0, estVals/3),
		fields: make([]Field, 0, estVals/2),
		strBuf: make([]byte, 0, len(src)/4),
	}
	p := grammarParser{
		src:          src,
		tokens:       tokens,
		doc:          doc,
		itemScratch:  make([]int32, 0, 64),
		fieldScratch: make([]Field, 0, 64),
	}
	root := p.parseJSON()
	if p.hasErr {
		err := lineCol(src, p.errOffset)
		return nil, &err
	}
	if p.pos != len(tokens) {
		err := lineCol(src, int(tokens[p.pos].Start))
		return nil, &err
	}
	doc.root = root
	return doc, nil
}

// ---- Serializer ----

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

func main() {
	data := write(buildDocument(8000))
	var last string
	for r := 0; r < 5; r++ {
		doc, err := parseWithGrammar(data)
		if err != nil {
			last = fmt.Sprintf("error at %d:%d", err.Line, err.Column)
			break
		}
		var s Stats
		walkStats(&s, doc, doc.root)
		again := write(doc)
		last = fmt.Sprintf("values=%d sum=%.2f letters=%d same=%t", s.values, s.sum, s.letters, bytes.Equal(again, data))
	}
	fmt.Fprintf(os.Stdout, "bytes=%d %s\n", len(data), last)
}
