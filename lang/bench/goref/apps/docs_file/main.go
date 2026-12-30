package main

import (
	"fmt"
	"math"
	"math/bits"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ---- JSON Value & Slab ----

type Kind uint8

const (
	KindNull Kind = iota
	KindBool
	KindNum
	KindStr
	KindArr
	KindObj
)

type Field struct {
	Name  string
	Value Value
}

type Arr struct {
	Items []Value
}

type Obj struct {
	Fields []Field
}

type Value struct {
	Num  float64
	Str  string
	Arr  *Arr
	Obj  *Obj
	Kind Kind
	Bool bool
}

var valNull = Value{Kind: KindNull}

func valBool(b bool) Value   { return Value{Kind: KindBool, Bool: b} }
func valNum(n float64) Value { return Value{Kind: KindNum, Num: n} }
func valStr(s string) Value  { return Value{Kind: KindStr, Str: s} }

type docSlab struct {
	objs   []Obj
	arrs   []Arr
	fields []Field
	vals   []Value
}

func (s *docSlab) allocObj(fields []Field) Value {
	n := len(fields)
	var dst []Field
	if n > 0 {
		if len(s.fields)+n > cap(s.fields) {
			capSize := 8192
			if n > capSize {
				capSize = n
			}
			s.fields = make([]Field, 0, capSize)
		}
		start := len(s.fields)
		s.fields = append(s.fields, fields...)
		dst = s.fields[start : start+n : start+n]
	}
	if len(s.objs) == cap(s.objs) {
		s.objs = make([]Obj, 0, 2048)
	}
	s.objs = append(s.objs, Obj{Fields: dst})
	return Value{Kind: KindObj, Obj: &s.objs[len(s.objs)-1]}
}

func (s *docSlab) allocObjCap(n int) (*Obj, []Field) {
	var dst []Field
	if n > 0 {
		if len(s.fields)+n > cap(s.fields) {
			capSize := 8192
			if n > capSize {
				capSize = n
			}
			s.fields = make([]Field, 0, capSize)
		}
		start := len(s.fields)
		s.fields = s.fields[:start+n]
		dst = s.fields[start : start+n : start+n]
	}
	if len(s.objs) == cap(s.objs) {
		s.objs = make([]Obj, 0, 2048)
	}
	s.objs = append(s.objs, Obj{Fields: dst})
	return &s.objs[len(s.objs)-1], dst
}

func (s *docSlab) allocArr(items []Value) Value {
	n := len(items)
	var dst []Value
	if n > 0 {
		if len(s.vals)+n > cap(s.vals) {
			capSize := 8192
			if n > capSize {
				capSize = n
			}
			s.vals = make([]Value, 0, capSize)
		}
		start := len(s.vals)
		s.vals = append(s.vals, items...)
		dst = s.vals[start : start+n : start+n]
	}
	if len(s.arrs) == cap(s.arrs) {
		s.arrs = make([]Arr, 0, 2048)
	}
	s.arrs = append(s.arrs, Arr{Items: dst})
	return Value{Kind: KindArr, Arr: &s.arrs[len(s.arrs)-1]}
}

func fieldsOf(v Value) []Field {
	if v.Kind == KindObj && v.Obj != nil {
		return v.Obj.Fields
	}
	return nil
}

func itemsOf(v Value) []Value {
	if v.Kind == KindArr && v.Arr != nil {
		return v.Arr.Items
	}
	return nil
}

func textIn(v Value) string {
	if v.Kind == KindStr {
		return v.Str
	}
	return ""
}

func numberIn(v Value) float64 {
	if v.Kind == KindNum {
		return v.Num
	}
	return 0
}

func truth(v Value) bool {
	switch v.Kind {
	case KindBool:
		return v.Bool
	case KindNull:
		return false
	case KindNum:
		return v.Num != 0
	default:
		return true
	}
}

func fieldLookup(doc Value, name string) (Value, bool) {
	if doc.Kind != KindObj || doc.Obj == nil {
		return valNull, false
	}
	fields := doc.Obj.Fields
	for i := range fields {
		if fields[i].Name == name {
			return fields[i].Value, true
		}
	}
	return valNull, false
}

func atPath(doc Value, path []string) (Value, bool) {
	cur := doc
	for _, seg := range path {
		if cur.Kind != KindObj || cur.Obj == nil {
			return valNull, false
		}
		fields := cur.Obj.Fields
		found := false
		for i := range fields {
			if fields[i].Name == seg {
				cur = fields[i].Value
				found = true
				break
			}
		}
		if !found {
			return valNull, false
		}
	}
	return cur, true
}

func reachPath(doc Value, path []string) Value {
	v, ok := atPath(doc, path)
	if !ok {
		return valNull
	}
	return v
}

func compareValue(a, b Value) int {
	if a.Kind != b.Kind {
		if a.Kind < b.Kind {
			return -1
		}
		return 1
	}
	switch a.Kind {
	case KindNull:
		return 0
	case KindBool:
		if a.Bool == b.Bool {
			return 0
		}
		if !a.Bool {
			return -1
		}
		return 1
	case KindNum:
		if a.Num < b.Num {
			return -1
		}
		if a.Num > b.Num {
			return 1
		}
		return 0
	case KindStr:
		if a.Str < b.Str {
			return -1
		}
		if a.Str > b.Str {
			return 1
		}
		return 0
	case KindArr:
		ai, bi := itemsOf(a), itemsOf(b)
		n := len(ai)
		if len(bi) < n {
			n = len(bi)
		}
		for i := 0; i < n; i++ {
			if c := compareValue(ai[i], bi[i]); c != 0 {
				return c
			}
		}
		if len(ai) < len(bi) {
			return -1
		}
		if len(ai) > len(bi) {
			return 1
		}
		return 0
	case KindObj:
		af, bf := fieldsOf(a), fieldsOf(b)
		n := len(af)
		if len(bf) < n {
			n = len(bf)
		}
		for i := 0; i < n; i++ {
			if af[i].Name < bf[i].Name {
				return -1
			}
			if af[i].Name > bf[i].Name {
				return 1
			}
			if c := compareValue(af[i].Value, bf[i].Value); c != 0 {
				return c
			}
		}
		if len(af) < len(bf) {
			return -1
		}
		if len(af) > len(bf) {
			return 1
		}
		return 0
	}
	return 0
}

func equalValue(a, b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case KindNull:
		return true
	case KindBool:
		return a.Bool == b.Bool
	case KindNum:
		return a.Num == b.Num
	case KindStr:
		return a.Str == b.Str
	default:
		return compareValue(a, b) == 0
	}
}

// ---- JSON Parser & Serializer ----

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

type jsonParser struct {
	src    string
	pos    int
	slab   *docSlab
	strTmp []byte
	valTmp []Value
	fldTmp []Field
	hasErr bool
}

func (p *jsonParser) skipSpace() {
	s := p.src
	i := p.pos
	n := len(s)
	for i < n && isSpace[s[i]] {
		i++
	}
	p.pos = i
}

func hex4Str(s string, at int) int {
	if at+4 > len(s) {
		return -1
	}
	d0 := hexVal[s[at]]
	d1 := hexVal[s[at+1]]
	d2 := hexVal[s[at+2]]
	d3 := hexVal[s[at+3]]
	if (d0 | d1 | d2 | d3) < 0 {
		return -1
	}
	return int(d0)<<12 | int(d1)<<8 | int(d2)<<4 | int(d3)
}

func (p *jsonParser) parseString() string {
	s := p.src
	n := len(s)
	i := p.pos + 1
	from := i
	for i < n {
		c := s[i]
		if c == '"' {
			p.pos = i + 1
			return s[from:i]
		}
		if c == '\\' {
			break
		}
		if c < 32 {
			p.hasErr = true
			return ""
		}
		i++
	}
	if i >= n {
		p.hasErr = true
		return ""
	}
	buf := append(p.strTmp[:0], s[from:i]...)
	segStart := i
	for {
		if i >= n {
			p.hasErr = true
			return ""
		}
		c := s[i]
		if c == '"' {
			if i > segStart {
				buf = append(buf, s[segStart:i]...)
			}
			p.pos = i + 1
			p.strTmp = buf
			return string(buf)
		}
		if c == '\\' {
			if i > segStart {
				buf = append(buf, s[segStart:i]...)
			}
			if i+1 >= n {
				p.hasErr = true
				return ""
			}
			e := s[i+1]
			if e == 'u' {
				code := hex4Str(s, i+2)
				if code < 0 {
					p.hasErr = true
					return ""
				}
				var r rune
				if code >= 0xd800 && code < 0xdc00 {
					if i+7 >= n || s[i+6] != '\\' || s[i+7] != 'u' {
						p.hasErr = true
						return ""
					}
					low := hex4Str(s, i+8)
					if low < 0xdc00 || low >= 0xe000 {
						p.hasErr = true
						return ""
					}
					r = rune(((code - 0xd800) << 10) + (low - 0xdc00) + 0x10000)
					i += 12
				} else {
					r = rune(code)
					i += 6
				}
				buf = utf8.AppendRune(buf, r)
				segStart = i
				continue
			}
			rep := simpleEsc[e]
			if rep == 0 {
				p.hasErr = true
				return ""
			}
			buf = append(buf, rep)
			i += 2
			segStart = i
			continue
		}
		if c < 32 {
			p.hasErr = true
			return ""
		}
		i++
	}
}

func (p *jsonParser) parseNumber() Value {
	s := p.src
	n := len(s)
	start := p.pos
	i := start
	neg := false
	if i < n && s[i] == '-' {
		neg = true
		i++
	}
	if i >= n {
		p.hasErr = true
		return valNull
	}
	var mant uint64
	digits := 0
	if s[i] == '0' {
		i++
		digits = 1
	} else if s[i] >= '1' && s[i] <= '9' {
		for i < n && s[i] >= '0' && s[i] <= '9' {
			if digits < 16 {
				mant = mant*10 + uint64(s[i]-'0')
			}
			digits++
			i++
		}
	} else {
		p.hasErr = true
		return valNull
	}
	fracDigits := 0
	if i < n && s[i] == '.' {
		i++
		if i >= n || s[i] < '0' || s[i] > '9' {
			p.hasErr = true
			return valNull
		}
		for i < n && s[i] >= '0' && s[i] <= '9' {
			if digits < 16 {
				mant = mant*10 + uint64(s[i]-'0')
			}
			digits++
			fracDigits++
			i++
		}
	}
	hasExp := false
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		hasExp = true
		i++
		if i < n && (s[i] == '+' || s[i] == '-') {
			i++
		}
		if i >= n || s[i] < '0' || s[i] > '9' {
			p.hasErr = true
			return valNull
		}
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	p.pos = i
	if !hasExp && digits <= 15 && fracDigits < len(pow10Table) {
		f := float64(mant)
		if fracDigits > 0 {
			f /= pow10Table[fracDigits]
		}
		if neg {
			f = -f
		}
		return valNum(f)
	}
	f, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		p.hasErr = true
		return valNull
	}
	return valNum(f)
}

func (p *jsonParser) parseValue(depth int) Value {
	p.skipSpace()
	s := p.src
	n := len(s)
	i := p.pos
	if i >= n {
		p.hasErr = true
		return valNull
	}
	switch s[i] {
	case '"':
		str := p.parseString()
		return valStr(str)
	case '[':
		if depth == 512 {
			p.hasErr = true
			return valNull
		}
		p.pos = i + 1
		p.skipSpace()
		if p.pos < n && s[p.pos] == ']' {
			p.pos++
			return p.slab.allocArr(nil)
		}
		base := len(p.valTmp)
		for {
			v := p.parseValue(depth + 1)
			if p.hasErr {
				return valNull
			}
			p.valTmp = append(p.valTmp, v)
			p.skipSpace()
			if p.pos < n && s[p.pos] == ',' {
				p.pos++
				continue
			}
			if p.pos < n && s[p.pos] == ']' {
				p.pos++
				res := p.slab.allocArr(p.valTmp[base:])
				p.valTmp = p.valTmp[:base]
				return res
			}
			p.hasErr = true
			return valNull
		}
	case '{':
		if depth == 512 {
			p.hasErr = true
			return valNull
		}
		p.pos = i + 1
		p.skipSpace()
		if p.pos < n && s[p.pos] == '}' {
			p.pos++
			return p.slab.allocObj(nil)
		}
		base := len(p.fldTmp)
		for {
			p.skipSpace()
			if p.pos >= n || s[p.pos] != '"' {
				p.hasErr = true
				return valNull
			}
			name := p.parseString()
			if p.hasErr {
				return valNull
			}
			p.skipSpace()
			if p.pos >= n || s[p.pos] != ':' {
				p.hasErr = true
				return valNull
			}
			p.pos++
			v := p.parseValue(depth + 1)
			if p.hasErr {
				return valNull
			}
			p.fldTmp = append(p.fldTmp, Field{Name: name, Value: v})
			p.skipSpace()
			if p.pos < n && s[p.pos] == ',' {
				p.pos++
				continue
			}
			if p.pos < n && s[p.pos] == '}' {
				p.pos++
				res := p.slab.allocObj(p.fldTmp[base:])
				p.fldTmp = p.fldTmp[:base]
				return res
			}
			p.hasErr = true
			return valNull
		}
	case 't':
		if i+4 <= n && s[i:i+4] == "true" {
			p.pos = i + 4
			return valBool(true)
		}
		p.hasErr = true
		return valNull
	case 'f':
		if i+5 <= n && s[i:i+5] == "false" {
			p.pos = i + 5
			return valBool(false)
		}
		p.hasErr = true
		return valNull
	case 'n':
		if i+4 <= n && s[i:i+4] == "null" {
			p.pos = i + 4
			return valNull
		}
		p.hasErr = true
		return valNull
	default:
		return p.parseNumber()
	}
}

func (p *jsonParser) parseLine(s string) (Value, bool) {
	p.src = s
	p.pos = 0
	p.hasErr = false
	p.valTmp = p.valTmp[:0]
	p.fldTmp = p.fldTmp[:0]
	v := p.parseValue(0)
	if p.hasErr {
		return valNull, false
	}
	p.skipSpace()
	if p.pos != len(s) {
		return valNull, false
	}
	return v, true
}

func parseJSON(s string, slab *docSlab) (Value, bool) {
	p := jsonParser{slab: slab}
	return p.parseLine(s)
}

const hexDigits = "0123456789abcdef"

func appendQuotedStr(dst []byte, s string) []byte {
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

func appendJSON(dst []byte, v Value) []byte {
	switch v.Kind {
	case KindNull:
		return append(dst, "null"...)
	case KindBool:
		if v.Bool {
			return append(dst, "true"...)
		}
		return append(dst, "false"...)
	case KindNum:
		return appendNumber(dst, v.Num)
	case KindStr:
		return appendQuotedStr(dst, v.Str)
	case KindArr:
		dst = append(dst, '[')
		items := itemsOf(v)
		for i := range items {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendJSON(dst, items[i])
		}
		return append(dst, ']')
	case KindObj:
		dst = append(dst, '{')
		fields := fieldsOf(v)
		for i := range fields {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendQuotedStr(dst, fields[i].Name)
			dst = append(dst, ':')
			dst = appendJSON(dst, fields[i].Value)
		}
		return append(dst, '}')
	}
	return dst
}

// ---- Query Compiler ----

type Pred func(doc Value) bool
type Test func(val Value, found bool) bool

func anyOf(val Value, holds func(Value) bool) bool {
	if holds(val) {
		return true
	}
	if val.Kind == KindArr && val.Arr != nil {
		items := val.Arr.Items
		for i := range items {
			if holds(items[i]) {
				return true
			}
		}
	}
	return false
}

func equalTo(wanted Value) Test {
	switch wanted.Kind {
	case KindNull:
		return func(val Value, found bool) bool {
			if !found {
				return true
			}
			if val.Kind == KindNull {
				return true
			}
			if val.Kind == KindArr && val.Arr != nil {
				items := val.Arr.Items
				for i := range items {
					if items[i].Kind == KindNull {
						return true
					}
				}
			}
			return false
		}
	case KindStr:
		w := wanted.Str
		return func(val Value, found bool) bool {
			if !found {
				return false
			}
			if val.Kind == KindStr {
				return val.Str == w
			}
			if val.Kind == KindArr && val.Arr != nil {
				items := val.Arr.Items
				for i := range items {
					if items[i].Kind == KindStr && items[i].Str == w {
						return true
					}
				}
			}
			return false
		}
	case KindNum:
		w := wanted.Num
		return func(val Value, found bool) bool {
			if !found {
				return false
			}
			if val.Kind == KindNum {
				return val.Num == w
			}
			if val.Kind == KindArr && val.Arr != nil {
				items := val.Arr.Items
				for i := range items {
					if items[i].Kind == KindNum && items[i].Num == w {
						return true
					}
				}
			}
			return false
		}
	case KindBool:
		w := wanted.Bool
		return func(val Value, found bool) bool {
			if !found {
				return false
			}
			if val.Kind == KindBool {
				return val.Bool == w
			}
			if val.Kind == KindArr && val.Arr != nil {
				items := val.Arr.Items
				for i := range items {
					if items[i].Kind == KindBool && items[i].Bool == w {
						return true
					}
				}
			}
			return false
		}
	default:
		return func(val Value, found bool) bool {
			if !found {
				return false
			}
			return anyOf(val, func(v Value) bool { return equalValue(v, wanted) })
		}
	}
}

func compared(wanted Value, op int) Test {
	if wanted.Kind == KindNum {
		w := wanted.Num
		matchNum := func(x float64) bool {
			switch op {
			case 0:
				return x > w
			case 1:
				return x >= w
			case 2:
				return x < w
			default:
				return x <= w
			}
		}
		return func(val Value, found bool) bool {
			if !found {
				return false
			}
			if val.Kind == KindNum {
				return matchNum(val.Num)
			}
			if val.Kind == KindArr && val.Arr != nil {
				items := val.Arr.Items
				for i := range items {
					if items[i].Kind == KindNum && matchNum(items[i].Num) {
						return true
					}
				}
			}
			return false
		}
	}
	return func(val Value, found bool) bool {
		if !found {
			return false
		}
		return anyOf(val, func(v Value) bool {
			if v.Kind != wanted.Kind {
				return false
			}
			c := compareValue(v, wanted)
			switch op {
			case 0:
				return c > 0
			case 1:
				return c >= 0
			case 2:
				return c < 0
			default:
				return c <= 0
			}
		})
	}
}

func compileOperator(name string, wanted Value) Test {
	switch name {
	case "$eq":
		return equalTo(wanted)
	case "$ne":
		same := equalTo(wanted)
		return func(val Value, found bool) bool { return !same(val, found) }
	case "$gt":
		return compared(wanted, 0)
	case "$gte":
		return compared(wanted, 1)
	case "$lt":
		return compared(wanted, 2)
	case "$lte":
		return compared(wanted, 3)
	case "$in":
		items := itemsOf(wanted)
		each := make([]Test, len(items))
		for i, it := range items {
			each[i] = equalTo(it)
		}
		return func(val Value, found bool) bool {
			for _, t := range each {
				if t(val, found) {
					return true
				}
			}
			return false
		}
	case "$nin":
		items := itemsOf(wanted)
		each := make([]Test, len(items))
		for i, it := range items {
			each[i] = equalTo(it)
		}
		return func(val Value, found bool) bool {
			for _, t := range each {
				if t(val, found) {
					return false
				}
			}
			return true
		}
	case "$all":
		items := itemsOf(wanted)
		each := make([]Test, len(items))
		for i, it := range items {
			each[i] = equalTo(it)
		}
		return func(val Value, found bool) bool {
			for _, t := range each {
				if !t(val, found) {
					return false
				}
			}
			return true
		}
	case "$exists":
		want := truth(wanted)
		return func(_ Value, found bool) bool { return found == want }
	case "$size":
		want := numberIn(wanted)
		return func(val Value, found bool) bool {
			if !found {
				return 0 == want
			}
			return float64(len(itemsOf(val))) == want
		}
	case "$elemMatch":
		within := compileQuery(wanted)
		return func(val Value, found bool) bool {
			if !found {
				return false
			}
			for _, item := range itemsOf(val) {
				if within(item) {
					return true
				}
			}
			return false
		}
	case "$not":
		inner := compileCondition(wanted)
		return func(val Value, found bool) bool { return !inner(val, found) }
	default:
		return func(_ Value, _ bool) bool { return false }
	}
}

func compileCondition(wanted Value) Test {
	fields := fieldsOf(wanted)
	if len(fields) > 0 && len(fields[0].Name) > 0 && fields[0].Name[0] == '$' {
		if len(fields) == 1 {
			return compileOperator(fields[0].Name, fields[0].Value)
		}
		tests := make([]Test, len(fields))
		for i, f := range fields {
			tests[i] = compileOperator(f.Name, f.Value)
		}
		return func(val Value, found bool) bool {
			for _, t := range tests {
				if !t(val, found) {
					return false
				}
			}
			return true
		}
	}
	return equalTo(wanted)
}

func compileClause(name string, wanted Value) Pred {
	if len(name) > 0 && name[0] == '$' {
		items := itemsOf(wanted)
		subs := make([]Pred, len(items))
		for i, it := range items {
			subs[i] = compileQuery(it)
		}
		switch name {
		case "$and":
			return func(doc Value) bool {
				for _, q := range subs {
					if !q(doc) {
						return false
					}
				}
				return true
			}
		case "$or":
			return func(doc Value) bool {
				for _, q := range subs {
					if q(doc) {
						return true
					}
				}
				return false
			}
		case "$nor":
			return func(doc Value) bool {
				for _, q := range subs {
					if q(doc) {
						return false
					}
				}
				return true
			}
		}
	}
	test := compileCondition(wanted)
	if strings.IndexByte(name, '.') < 0 {
		return func(doc Value) bool {
			v, ok := fieldLookup(doc, name)
			return test(v, ok)
		}
	}
	path := strings.Split(name, ".")
	return func(doc Value) bool {
		v, ok := atPath(doc, path)
		return test(v, ok)
	}
}

func compileQuery(query Value) Pred {
	fields := fieldsOf(query)
	if len(fields) == 0 {
		return func(Value) bool { return true }
	}
	if len(fields) == 1 {
		return compileClause(fields[0].Name, fields[0].Value)
	}
	clauses := make([]Pred, len(fields))
	for i, f := range fields {
		clauses[i] = compileClause(f.Name, f.Value)
	}
	return func(doc Value) bool {
		for _, c := range clauses {
			if !c(doc) {
				return false
			}
		}
		return true
	}
}

// ---- Secondary Index & Collection ----

type IndexKey struct {
	Num  float64
	Str  string
	Kind Kind
	Bool bool
}

func makeIndexKey(v Value) (IndexKey, bool) {
	switch v.Kind {
	case KindNull:
		return IndexKey{Kind: KindNull}, true
	case KindBool:
		return IndexKey{Kind: KindBool, Bool: v.Bool}, true
	case KindNum:
		return IndexKey{Kind: KindNum, Num: v.Num}, true
	case KindStr:
		return IndexKey{Kind: KindStr, Str: v.Str}, true
	default:
		return IndexKey{}, false
	}
}

func compareIndexKey(a, b IndexKey) int {
	if a.Kind != b.Kind {
		if a.Kind < b.Kind {
			return -1
		}
		return 1
	}
	switch a.Kind {
	case KindBool:
		if a.Bool == b.Bool {
			return 0
		}
		if !a.Bool {
			return -1
		}
		return 1
	case KindNum:
		if a.Num < b.Num {
			return -1
		}
		if a.Num > b.Num {
			return 1
		}
		return 0
	case KindStr:
		if a.Str < b.Str {
			return -1
		}
		if a.Str > b.Str {
			return 1
		}
		return 0
	default:
		return 0
	}
}

type idSet struct {
	baseWord int
	words    []uint64
	count    int
}

func (s *idSet) add(id int) {
	w := id >> 6
	mask := uint64(1) << (uint(id) & 63)
	if len(s.words) == 0 {
		s.baseWord = w
		s.words = []uint64{mask}
		s.count = 1
		return
	}
	if w < s.baseWord {
		diff := s.baseWord - w
		nw := make([]uint64, len(s.words)+diff)
		copy(nw[diff:], s.words)
		s.words = nw
		s.baseWord = w
		s.words[0] |= mask
		s.count++
		return
	}
	idx := w - s.baseWord
	if idx >= len(s.words) {
		if idx < cap(s.words) {
			oldLen := len(s.words)
			s.words = s.words[:idx+1]
			clear(s.words[oldLen:])
		} else {
			newCap := cap(s.words) * 2
			if newCap <= idx {
				newCap = idx + 16
			}
			nw := make([]uint64, idx+1, newCap)
			copy(nw, s.words)
			s.words = nw
		}
	}
	if s.words[idx]&mask == 0 {
		s.words[idx] |= mask
		s.count++
	}
}

func (s *idSet) remove(id int) {
	if s.count == 0 {
		return
	}
	w := id >> 6
	if w < s.baseWord {
		return
	}
	idx := w - s.baseWord
	if idx >= len(s.words) {
		return
	}
	mask := uint64(1) << (uint(id) & 63)
	if s.words[idx]&mask != 0 {
		s.words[idx] &^= mask
		s.count--
	}
}

func (s *idSet) collect(dst []int) []int {
	base := s.baseWord
	for i, word := range s.words {
		for word != 0 {
			tz := bits.TrailingZeros64(word)
			dst = append(dst, ((base+i)<<6)+tz)
			word &= word - 1
		}
	}
	return dst
}

type Index struct {
	name    string
	path    []string
	entries map[IndexKey]*idSet
}

type DocSlot struct {
	Doc     Value
	Present bool
}

type Collection struct {
	docs    []DocSlot
	count   int
	next    int
	indexes []*Index
	slab    docSlab
}

func newCollection(indexed []string) *Collection {
	idxs := make([]*Index, len(indexed))
	for i, name := range indexed {
		idxs[i] = &Index{
			name:    name,
			path:    strings.Split(name, "."),
			entries: make(map[IndexKey]*idSet, 64),
		}
	}
	return &Collection{
		docs:    make([]DocSlot, 1, 20001),
		next:    1,
		indexes: idxs,
	}
}

func (idx *Index) indexDoc(id int, doc Value) {
	var v Value
	var ok bool
	if len(idx.path) == 1 {
		v, ok = fieldLookup(doc, idx.path[0])
	} else {
		v, ok = atPath(doc, idx.path)
	}
	if !ok {
		return
	}
	if v.Kind == KindArr && v.Arr != nil {
		for _, item := range v.Arr.Items {
			if k, ok := makeIndexKey(item); ok {
				set := idx.entries[k]
				if set == nil {
					set = &idSet{}
					idx.entries[k] = set
				}
				set.add(id)
			}
		}
		return
	}
	if k, ok := makeIndexKey(v); ok {
		set := idx.entries[k]
		if set == nil {
			set = &idSet{}
			idx.entries[k] = set
		}
		set.add(id)
	}
}

func (idx *Index) unindexDoc(id int, doc Value) {
	var v Value
	var ok bool
	if len(idx.path) == 1 {
		v, ok = fieldLookup(doc, idx.path[0])
	} else {
		v, ok = atPath(doc, idx.path)
	}
	if !ok {
		return
	}
	if v.Kind == KindArr && v.Arr != nil {
		for _, item := range v.Arr.Items {
			if k, ok := makeIndexKey(item); ok {
				if set := idx.entries[k]; set != nil {
					set.remove(id)
					if set.count == 0 {
						delete(idx.entries, k)
					}
				}
			}
		}
		return
	}
	if k, ok := makeIndexKey(v); ok {
		if set := idx.entries[k]; set != nil {
			set.remove(id)
			if set.count == 0 {
				delete(idx.entries, k)
			}
		}
	}
}

func (c *Collection) insert(doc Value) {
	id := c.next
	c.next++
	c.docs = append(c.docs, DocSlot{Doc: doc, Present: true})
	c.count++
	for _, idx := range c.indexes {
		idx.indexDoc(id, doc)
	}
}

func (c *Collection) replace(id int, doc Value) {
	old := c.docs[id].Doc
	c.docs[id].Doc = doc
	for _, idx := range c.indexes {
		idx.unindexDoc(id, old)
		idx.indexDoc(id, doc)
	}
}

func (c *Collection) remove(id int) {
	if !c.docs[id].Present {
		return
	}
	old := c.docs[id].Doc
	c.docs[id] = DocSlot{}
	c.count--
	for _, idx := range c.indexes {
		idx.unindexDoc(id, old)
	}
}

type QueryPlan struct {
	useIndex bool
	ids      []int
}

func (idx *Index) planThrough(wanted Value) QueryPlan {
	switch wanted.Kind {
	case KindStr, KindNum, KindBool:
		k, _ := makeIndexKey(wanted)
		set := idx.entries[k]
		if set == nil || set.count == 0 {
			return QueryPlan{useIndex: true}
		}
		ids := make([]int, 0, set.count)
		return QueryPlan{useIndex: true, ids: set.collect(ids)}
	case KindObj:
		lowVal, hasLow := fieldLookup(wanted, "$gt")
		if !hasLow {
			lowVal, hasLow = fieldLookup(wanted, "$gte")
		}
		highVal, hasHigh := fieldLookup(wanted, "$lt")
		if !hasHigh {
			highVal, hasHigh = fieldLookup(wanted, "$lte")
		}
		if !hasLow && !hasHigh {
			return QueryPlan{}
		}
		var lowKey, highKey IndexKey
		if hasLow {
			var ok bool
			lowKey, ok = makeIndexKey(lowVal)
			if !ok {
				return QueryPlan{}
			}
		}
		if hasHigh {
			var ok bool
			highKey, ok = makeIndexKey(highVal)
			if !ok {
				return QueryPlan{}
			}
		}

		var sets []*idSet
		minBase := math.MaxInt
		maxEnd := 0
		estCount := 0
		for k, set := range idx.entries {
			if set.count == 0 {
				continue
			}
			if hasLow && compareIndexKey(k, lowKey) < 0 {
				continue
			}
			if hasHigh && compareIndexKey(k, highKey) > 0 {
				continue
			}
			sets = append(sets, set)
			if set.baseWord < minBase {
				minBase = set.baseWord
			}
			if end := set.baseWord + len(set.words); end > maxEnd {
				maxEnd = end
			}
			estCount += set.count
		}
		if len(sets) == 0 {
			return QueryPlan{useIndex: true}
		}
		if len(sets) == 1 {
			ids := make([]int, 0, sets[0].count)
			return QueryPlan{useIndex: true, ids: sets[0].collect(ids)}
		}
		union := make([]uint64, maxEnd-minBase)
		for _, set := range sets {
			off := set.baseWord - minBase
			for i, w := range set.words {
				union[off+i] |= w
			}
		}
		ids := make([]int, 0, estCount)
		for i, word := range union {
			for word != 0 {
				tz := bits.TrailingZeros64(word)
				ids = append(ids, ((minBase+i)<<6)+tz)
				word &= word - 1
			}
		}
		return QueryPlan{useIndex: true, ids: ids}
	default:
		return QueryPlan{}
	}
}

func (c *Collection) plan(query Value) QueryPlan {
	for _, f := range fieldsOf(query) {
		for _, idx := range c.indexes {
			if idx.name == f.Name {
				if p := idx.planThrough(f.Value); p.useIndex {
					return p
				}
				break
			}
		}
	}
	return QueryPlan{}
}

type FoundDoc struct {
	ID  int
	Doc Value
}

func (c *Collection) matching(query Value) []FoundDoc {
	holds := compileQuery(query)
	p := c.plan(query)
	if !p.useIndex {
		out := make([]FoundDoc, 0, 256)
		docs := c.docs
		for id := 1; id < len(docs); id++ {
			if docs[id].Present && holds(docs[id].Doc) {
				out = append(out, FoundDoc{ID: id, Doc: docs[id].Doc})
			}
		}
		return out
	}
	out := make([]FoundDoc, 0, len(p.ids))
	docs := c.docs
	for _, id := range p.ids {
		if id > 0 && id < len(docs) && docs[id].Present {
			doc := docs[id].Doc
			if holds(doc) {
				out = append(out, FoundDoc{ID: id, Doc: doc})
			}
		}
	}
	return out
}

func (c *Collection) find(query Value) []Value {
	holds := compileQuery(query)
	p := c.plan(query)
	if !p.useIndex {
		out := make([]Value, 0, 256)
		docs := c.docs
		for id := 1; id < len(docs); id++ {
			if docs[id].Present && holds(docs[id].Doc) {
				out = append(out, docs[id].Doc)
			}
		}
		return out
	}
	out := make([]Value, 0, len(p.ids))
	docs := c.docs
	for _, id := range p.ids {
		if id > 0 && id < len(docs) && docs[id].Present {
			doc := docs[id].Doc
			if holds(doc) {
				out = append(out, doc)
			}
		}
	}
	return out
}

func (c *Collection) explain(query Value) string {
	p := c.plan(query)
	if !p.useIndex {
		return "scan of " + strconv.Itoa(c.count)
	}
	return "index, " + strconv.Itoa(len(p.ids)) + " candidates"
}

// ---- Sort & Project ----

type sortKey struct {
	path []string
	down bool
}

func sortedDocs(docs []Value, spec Value) []Value {
	fields := fieldsOf(spec)
	if len(docs) <= 1 || len(fields) == 0 {
		out := make([]Value, len(docs))
		copy(out, docs)
		return out
	}
	keys := make([]sortKey, len(fields))
	for i := range fields {
		keys[i] = sortKey{path: strings.Split(fields[i].Name, "."), down: numberIn(fields[i].Value) < 0}
	}
	n := len(docs)
	nk := len(keys)
	keyBuf := make([]Value, n*nk)
	order := make([]int, n)
	for i := 0; i < n; i++ {
		order[i] = i
		d := docs[i]
		base := i * nk
		for j, k := range keys {
			if len(k.path) == 1 {
				v, _ := fieldLookup(d, k.path[0])
				keyBuf[base+j] = v
			} else {
				keyBuf[base+j] = reachPath(d, k.path)
			}
		}
	}
	slices.SortStableFunc(order, func(ai, bi int) int {
		ab, bb := ai*nk, bi*nk
		for j, k := range keys {
			c := compareValue(keyBuf[ab+j], keyBuf[bb+j])
			if c != 0 {
				if k.down {
					return -c
				}
				return c
			}
		}
		return 0
	})
	out := make([]Value, n)
	for i, idx := range order {
		out[i] = docs[idx]
	}
	return out
}

func projectedDocs(docs []Value, spec Value, slab *docSlab) []Value {
	specFields := fieldsOf(spec)
	paths := make([][]string, len(specFields))
	for i, f := range specFields {
		paths[i] = strings.Split(f.Name, ".")
	}
	out := make([]Value, len(docs))
	tmp := make([]Field, 0, len(specFields))
	for i, d := range docs {
		tmp = tmp[:0]
		for j, f := range specFields {
			if v, ok := atPath(d, paths[j]); ok {
				tmp = append(tmp, Field{Name: f.Name, Value: v})
			}
		}
		out[i] = slab.allocObj(tmp)
	}
	return out
}

// ---- Updates ----

func setAt(doc Value, path []string, value Value, slab *docSlab) Value {
	name := path[0]
	oldFields := fieldsOf(doc)
	inner := value
	if len(path) > 1 {
		cur, ok := fieldLookup(doc, name)
		if !ok {
			cur = slab.allocObj(nil)
		}
		inner = setAt(cur, path[1:], value, slab)
	}
	for i := range oldFields {
		if oldFields[i].Name == name {
			o, dst := slab.allocObjCap(len(oldFields))
			copy(dst, oldFields)
			dst[i].Value = inner
			return Value{Kind: KindObj, Obj: o}
		}
	}
	o, dst := slab.allocObjCap(len(oldFields) + 1)
	copy(dst, oldFields)
	dst[len(oldFields)] = Field{Name: name, Value: inner}
	return Value{Kind: KindObj, Obj: o}
}

func unsetAt(doc Value, path []string, slab *docSlab) Value {
	name := path[0]
	oldFields := fieldsOf(doc)
	if len(path) == 1 {
		idx := -1
		for i := range oldFields {
			if oldFields[i].Name == name {
				idx = i
				break
			}
		}
		if idx < 0 {
			return doc
		}
		o, dst := slab.allocObjCap(len(oldFields) - 1)
		copy(dst, oldFields[:idx])
		copy(dst[idx:], oldFields[idx+1:])
		return Value{Kind: KindObj, Obj: o}
	}
	cur, ok := fieldLookup(doc, name)
	if !ok {
		return doc
	}
	updated := unsetAt(cur, path[1:], slab)
	return setAt(doc, path[:1], updated, slab)
}

type updateOp struct {
	kind  string
	path  []string
	value Value
}

func compileUpdate(update Value) []updateOp {
	var ops []updateOp
	for _, op := range fieldsOf(update) {
		for _, f := range fieldsOf(op.Value) {
			ops = append(ops, updateOp{
				kind:  op.Name,
				path:  strings.Split(f.Name, "."),
				value: f.Value,
			})
		}
	}
	return ops
}

func applyUpdate(doc Value, ops []updateOp, slab *docSlab) Value {
	cur := doc
	for _, op := range ops {
		switch op.kind {
		case "$set":
			cur = setAt(cur, op.path, op.value, slab)
		case "$inc":
			prev := numberIn(reachPath(cur, op.path))
			cur = setAt(cur, op.path, valNum(prev+numberIn(op.value)), slab)
		case "$push":
			oldItems := itemsOf(reachPath(cur, op.path))
			tmp := make([]Value, len(oldItems)+1)
			copy(tmp, oldItems)
			tmp[len(oldItems)] = op.value
			cur = setAt(cur, op.path, slab.allocArr(tmp), slab)
		case "$unset":
			cur = unsetAt(cur, op.path, slab)
		}
	}
	return cur
}

func (c *Collection) updateMany(query, update Value) {
	ops := compileUpdate(update)
	matches := c.matching(query)
	for _, m := range matches {
		next := applyUpdate(m.Doc, ops, &c.slab)
		c.replace(m.ID, next)
	}
}

func (c *Collection) deleteMany(query Value) {
	matches := c.matching(query)
	for _, m := range matches {
		c.remove(m.ID)
	}
}

// ---- Aggregation Pipeline ----

type compiledExpr struct {
	isRef bool
	path  []string
	lit   Value
}

func compileExpr(expr Value) compiledExpr {
	if expr.Kind == KindStr && len(expr.Str) > 0 && expr.Str[0] == '$' {
		return compiledExpr{isRef: true, path: strings.Split(expr.Str[1:], ".")}
	}
	return compiledExpr{lit: expr}
}

func (e compiledExpr) eval(doc Value) Value {
	if !e.isRef {
		return e.lit
	}
	if len(e.path) == 1 {
		v, ok := fieldLookup(doc, e.path[0])
		if !ok {
			return valNull
		}
		return v
	}
	return reachPath(doc, e.path)
}

type accSpec struct {
	field string
	kind  string
	expr  compiledExpr
}

type accState struct {
	total   float64
	count   int
	best    Value
	hasBest bool
	pushed  []Value
}

type groupBucket struct {
	key  Value
	accs []accState
}

func groupDocs(docs []Value, spec Value, slab *docSlab) []Value {
	idVal, _ := fieldLookup(spec, "_id")
	idExpr := compileExpr(idVal)

	specFields := fieldsOf(spec)
	accs := make([]accSpec, 0, len(specFields))
	for _, f := range specFields {
		if f.Name == "_id" {
			continue
		}
		af := fieldsOf(f.Value)
		if len(af) > 0 {
			accs = append(accs, accSpec{
				field: f.Name,
				kind:  af[0].Name,
				expr:  compileExpr(af[0].Value),
			})
		} else {
			accs = append(accs, accSpec{field: f.Name})
		}
	}

	scalarMap := make(map[IndexKey]*groupBucket, 16)
	var buckets []*groupBucket

	for di := range docs {
		d := docs[di]
		key := idExpr.eval(d)
		var b *groupBucket
		if ik, ok := makeIndexKey(key); ok {
			b = scalarMap[ik]
			if b == nil {
				b = &groupBucket{key: key, accs: make([]accState, len(accs))}
				scalarMap[ik] = b
				buckets = append(buckets, b)
			}
		} else {
			for _, cand := range buckets {
				if equalValue(cand.key, key) {
					b = cand
					break
				}
			}
			if b == nil {
				b = &groupBucket{key: key, accs: make([]accState, len(accs))}
				buckets = append(buckets, b)
			}
		}

		for i, a := range accs {
			st := &b.accs[i]
			v := a.expr.eval(d)
			switch a.kind {
			case "$sum":
				st.total += numberIn(v)
			case "$avg":
				st.total += numberIn(v)
				st.count++
			case "$min":
				if !st.hasBest || compareValue(v, st.best) < 0 {
					st.best = v
					st.hasBest = true
				}
			case "$max":
				if !st.hasBest || compareValue(st.best, v) < 0 {
					st.best = v
					st.hasBest = true
				}
			case "$push":
				st.pushed = append(st.pushed, v)
			}
		}
	}

	slices.SortFunc(buckets, func(a, b *groupBucket) int {
		return compareValue(a.key, b.key)
	})

	out := make([]Value, len(buckets))
	for i, b := range buckets {
		o, dst := slab.allocObjCap(1 + len(accs))
		dst[0] = Field{Name: "_id", Value: b.key}
		for j, a := range accs {
			st := &b.accs[j]
			var res Value
			switch a.kind {
			case "$sum":
				res = valNum(st.total)
			case "$avg":
				res = valNum(st.total / float64(st.count))
			case "$min", "$max":
				if st.hasBest {
					res = st.best
				} else {
					res = valNull
				}
			case "$push":
				res = slab.allocArr(st.pushed)
			default:
				res = valNull
			}
			dst[1+j] = Field{Name: a.field, Value: res}
		}
		out[i] = Value{Kind: KindObj, Obj: o}
	}
	return out
}

func unwindDocs(docs []Value, expr Value, slab *docSlab) []Value {
	name := textIn(expr)
	path := strings.Split(name[1:], ".")
	out := make([]Value, 0, len(docs)*2)
	if len(path) == 1 {
		seg := path[0]
		for i := range docs {
			d := docs[i]
			if d.Kind != KindObj || d.Obj == nil {
				continue
			}
			oldFields := d.Obj.Fields
			fIdx := -1
			for j := range oldFields {
				if oldFields[j].Name == seg {
					fIdx = j
					break
				}
			}
			if fIdx < 0 {
				continue
			}
			items := itemsOf(oldFields[fIdx].Value)
			for j := range items {
				o, dst := slab.allocObjCap(len(oldFields))
				copy(dst, oldFields)
				dst[fIdx].Value = items[j]
				out = append(out, Value{Kind: KindObj, Obj: o})
			}
		}
		return out
	}
	for i := range docs {
		d := docs[i]
		items := itemsOf(reachPath(d, path))
		for j := range items {
			out = append(out, setAt(d, path, items[j], slab))
		}
	}
	return out
}

func (c *Collection) aggregate(pipeline Value) []Value {
	var tmpSlab docSlab
	docs := make([]Value, 0, c.count)
	for id := 1; id < len(c.docs); id++ {
		if c.docs[id].Present {
			docs = append(docs, c.docs[id].Doc)
		}
	}
	for _, stageObj := range itemsOf(pipeline) {
		for _, f := range fieldsOf(stageObj) {
			switch f.Name {
			case "$match":
				holds := compileQuery(f.Value)
				n := 0
				for di := range docs {
					if holds(docs[di]) {
						docs[n] = docs[di]
						n++
					}
				}
				docs = docs[:n]
			case "$group":
				docs = groupDocs(docs, f.Value, &tmpSlab)
			case "$sort":
				docs = sortedDocs(docs, f.Value)
			case "$project":
				docs = projectedDocs(docs, f.Value, &tmpSlab)
			case "$unwind":
				docs = unwindDocs(docs, f.Value, &tmpSlab)
			case "$limit":
				k := int(math.Floor(numberIn(f.Value)))
				if k < 0 {
					k = 0
				}
				if k < len(docs) {
					docs = docs[:k]
				}
			case "$skip":
				k := int(math.Floor(numberIn(f.Value)))
				if k < 0 {
					k = 0
				}
				if k >= len(docs) {
					docs = docs[:0]
				} else {
					docs = docs[k:]
				}
			case "$count":
				o, dst := tmpSlab.allocObjCap(1)
				dst[0] = Field{Name: textIn(f.Value), Value: valNum(float64(len(docs)))}
				docs = []Value{{Kind: KindObj, Obj: o}}
			}
		}
	}
	return docs
}

// ---- People & File Log Store ----

var (
	cities = [5]string{"Pune", "Delhi", "Mumbai", "Chennai", "Kolkata"}
	skills = [5]string{"go", "db", "ml", "ops", "web"}
	teams  = [7]string{"t0", "t1", "t2", "t3", "t4", "t5", "t6"}
)

func buildPerson(i int, slab *docSlab) Value {
	var tagBuf [5]Value
	ntags := 0
	for k := 0; k < 5; k++ {
		if (i+k*3)%4 != 0 && ((i>>uint(k))&1) != 0 {
			tagBuf[ntags] = valStr(skills[k])
			ntags++
		}
	}
	tagsVal := slab.allocArr(tagBuf[:ntags])

	ownerObj, ownerFields := slab.allocObjCap(1)
	ownerFields[0] = Field{Name: "team", Value: valStr(teams[i%7])}

	nFields := 7
	hasNick := i%11 == 0
	if hasNick {
		nFields = 8
	}
	var nameBuf [16]byte
	nameBuf[0] = 'p'
	nameStr := string(strconv.AppendInt(nameBuf[:1], int64(i), 10))
	docObj, fields := slab.allocObjCap(nFields)
	fields[0] = Field{Name: "name", Value: valStr(nameStr)}
	fields[1] = Field{Name: "age", Value: valNum(float64((i*7919)%50 + 18))}
	fields[2] = Field{Name: "city", Value: valStr(cities[(i*31)%5])}
	fields[3] = Field{Name: "tags", Value: tagsVal}
	fields[4] = Field{Name: "score", Value: valNum(float64((i * 7907) % 1000))}
	fields[5] = Field{Name: "active", Value: valBool(i%3 != 0)}
	fields[6] = Field{Name: "owner", Value: Value{Kind: KindObj, Obj: ownerObj}}
	if hasNick {
		fields[7] = Field{Name: "nickname", Value: valStr("x")}
	}
	return Value{Kind: KindObj, Obj: docObj}
}

func mustJSON(s string, slab *docSlab) Value {
	v, ok := parseJSON(s, slab)
	if !ok {
		return valNull
	}
	return v
}

func shownDocs(docs []Value) string {
	n := len(docs)
	if n > 2 {
		n = 2
	}
	buf := make([]byte, 0, 256)
	for i := 0; i < n; i++ {
		if i > 0 {
			buf = append(buf, ' ')
		}
		buf = appendJSON(buf, docs[i])
	}
	return string(buf)
}

func asked(c *Collection, source string, qSlab *docSlab) string {
	q := mustJSON(source, qSlab)
	found := c.find(q)
	return fmt.Sprintf("%s\n  %s; %d found: %s", source, c.explain(q), len(found), shownDocs(found))
}

func piped(c *Collection, source string, qSlab *docSlab) string {
	out := c.aggregate(mustJSON(source, qSlab))
	var b strings.Builder
	b.Grow(len(source) + len(out)*96)
	b.WriteString(source)
	b.WriteString("\n  ")
	buf := make([]byte, 0, 128)
	for i, d := range out {
		if i > 0 {
			b.WriteString("\n  ")
		}
		buf = appendJSON(buf[:0], d)
		b.Write(buf)
	}
	return b.String()
}

func questions(c *Collection) string {
	var qSlab docSlab
	lines := []string{
		asked(c, `{"age":{"$gte":30,"$lt":33},"city":"Pune"}`, &qSlab),
		asked(c, `{"$or":[{"city":"Delhi"},{"score":{"$gt":990}}],"active":true}`, &qSlab),
		asked(c, `{"tags":"go","owner.team":{"$in":["t1","t2"]}}`, &qSlab),
		asked(c, `{"tags":{"$all":["go","db"]},"name":{"$ne":"p3"}}`, &qSlab),
		asked(c, `{"age":{"$not":{"$gt":20}},"nickname":{"$exists":false}}`, &qSlab),
		asked(c, `{"score":{"$lte":5},"tags":{"$size":2}}`, &qSlab),
	}

	mumbai := c.find(mustJSON(`{"city":"Mumbai"}`, &qSlab))
	s := sortedDocs(mumbai, mustJSON(`{"age":-1,"name":1}`, &qSlab))
	start := 5
	if start > len(s) {
		start = len(s)
	}
	end := start + 3
	if end > len(s) {
		end = len(s)
	}
	proj := projectedDocs(s[start:end], mustJSON(`{"name":1,"age":1}`, &qSlab), &qSlab)
	lines = append(lines,
		shownDocs(proj),
		piped(c, `[{"$match":{"active":true}},{"$group":{"_id":"$city","n":{"$sum":1},"total":{"$sum":"$score"},"oldest":{"$max":"$age"},"mean":{"$avg":"$age"}}},{"$sort":{"total":-1}}]`, &qSlab),
		piped(c, `[{"$unwind":"$tags"},{"$group":{"_id":"$tags","n":{"$sum":1}}},{"$sort":{"n":-1,"_id":1}},{"$limit":3}]`, &qSlab),
	)
	return strings.Join(lines, "\n")
}

var changeLines = []string{
	`{"op":"update","filter":{"city":"Pune"},"update":{"$inc":{"score":5},"$set":{"owner.checked":true},"$push":{"tags":"seen"}}}`,
	`{"op":"delete","filter":{"age":{"$lt":22}}}`,
	`{"op":"update","filter":{"nickname":{"$exists":true}},"update":{"$unset":{"nickname":1}}}`,
}

func applied(c *Collection, op Value) {
	kind, _ := fieldLookup(op, "op")
	filter, _ := fieldLookup(op, "filter")
	if kind.Kind == KindStr && kind.Str == "delete" {
		c.deleteMany(filter)
		return
	}
	upd, _ := fieldLookup(op, "update")
	c.updateMany(filter, upd)
}

func appendInsertLine(dst []byte, doc Value) []byte {
	dst = append(dst, `{"op":"insert","doc":`...)
	dst = appendJSON(dst, doc)
	dst = append(dst, '}', '\n')
	return dst
}

func writeInitialLog(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	var slab docSlab
	buf := make([]byte, 0, 160*1000)
	inChunk := 0
	for i := 0; i < 20000; i++ {
		doc := buildPerson(i, &slab)
		buf = appendInsertLine(buf, doc)
		inChunk++
		if inChunk == 1000 {
			if _, err := f.Write(buf); err != nil {
				_ = f.Close()
				return err
			}
			buf = buf[:0]
			inChunk = 0
			// Reset transient slab between chunks while building log lines.
			slab.objs = slab.objs[:0]
			slab.arrs = slab.arrs[:0]
			slab.fields = slab.fields[:0]
			slab.vals = slab.vals[:0]
		}
	}
	for _, ch := range changeLines {
		buf = append(buf, ch...)
		buf = append(buf, '\n')
		inChunk++
		if inChunk == 1000 {
			if _, err := f.Write(buf); err != nil {
				_ = f.Close()
				return err
			}
			buf = buf[:0]
			inChunk = 0
		}
	}
	if len(buf) > 0 {
		if _, err := f.Write(buf); err != nil {
			_ = f.Close()
			return err
		}
	}
	return f.Close()
}

func loadLog(path string) (*Collection, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	content := string(raw)

	c := newCollection([]string{"city", "age"})
	p := jsonParser{slab: &c.slab}
	pos := 0
	n := len(content)
	for pos < n {
		rel := strings.IndexByte(content[pos:], '\n')
		var end int
		if rel < 0 {
			end = n
		} else {
			end = pos + rel
		}
		line := content[pos:end]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if len(line) > 0 {
			if op, ok := p.parseLine(line); ok {
				if doc, hasDoc := fieldLookup(op, "doc"); hasDoc {
					c.insert(doc)
				} else {
					applied(c, op)
				}
			}
		}
		if rel < 0 {
			break
		}
		pos = end + 1
	}
	return c, nil
}

func compactLog(path string, c *Collection) error {
	tmpPath := path + ".new"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	buf := make([]byte, 0, 160*1000)
	inChunk := 0
	for id := 1; id < len(c.docs); id++ {
		if !c.docs[id].Present {
			continue
		}
		buf = appendInsertLine(buf, c.docs[id].Doc)
		inChunk++
		if inChunk == 1000 {
			if _, err := f.Write(buf); err != nil {
				_ = f.Close()
				return err
			}
			buf = buf[:0]
			inChunk = 0
		}
	}
	if len(buf) > 0 {
		if _, err := f.Write(buf); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}

func run() error {
	const logPath = "store.log"
	if err := writeInitialLog(logPath); err != nil {
		return err
	}
	info1, err := os.Stat(logPath)
	if err != nil {
		return err
	}
	first, err := loadLog(logPath)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "log of %d bytes: %d documents\n", info1.Size(), first.count)
	fmt.Fprintln(os.Stdout, questions(first))

	if err := compactLog(logPath, first); err != nil {
		return err
	}
	info2, err := os.Stat(logPath)
	if err != nil {
		return err
	}
	second, err := loadLog(logPath)
	if err != nil {
		return err
	}
	same := questions(second) == questions(first)
	fmt.Fprintf(os.Stdout, "compacted to %d bytes: %d documents, the same answers %t\n", info2.Size(), second.count, same)
	return os.Remove(logPath)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stdout, "the store could not be used")
	}
}
