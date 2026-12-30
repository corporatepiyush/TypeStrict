package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type jkind uint8

const (
	jNull jkind = iota
	jBool
	jNum
	jStr
	jArr
	jObj
)

type jval struct {
	kind jkind
	bval bool
	off  uint32
	cnt  uint32
	num  float64
	str  string
}

type jfield struct {
	name string
	val  jval
}

type jsonDoc struct {
	vals   []jval
	fields []jfield
}

type parseError struct {
	at   int
	what string
}

type parser struct {
	src string
	pos int
	doc jsonDoc
}

const maxDepth = 512

func (p *parser) skipSpace() {
	s := p.src
	i := p.pos
	n := len(s)
	for i < n {
		c := s[i]
		if c != ' ' && c != '\n' && c != '\t' && c != '\r' {
			break
		}
		i++
	}
	p.pos = i
}

func hexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c - 'a' + 10)
	case c >= 'A' && c <= 'F':
		return int(c - 'A' + 10)
	default:
		return -1
	}
}

func (p *parser) hex4(at int) int {
	if at+4 > len(p.src) {
		return -1
	}
	s := p.src
	d0 := hexDigit(s[at])
	d1 := hexDigit(s[at+1])
	d2 := hexDigit(s[at+2])
	d3 := hexDigit(s[at+3])
	if (d0 | d1 | d2 | d3) < 0 {
		return -1
	}
	return (d0 << 12) | (d1 << 8) | (d2 << 4) | d3
}

func (p *parser) parseString() (string, *parseError) {
	s := p.src
	n := len(s)
	i := p.pos + 1
	from := i
	var nonASCII byte

	for i < n {
		c := s[i]
		if c == '"' {
			sub := s[from:i]
			if nonASCII >= 0x80 && !utf8.ValidString(sub) {
				return "", &parseError{at: from, what: "not UTF-8"}
			}
			p.pos = i + 1
			return sub, nil
		}
		if c == '\\' {
			break
		}
		if c < 32 {
			return "", &parseError{at: i, what: "a control character in a string"}
		}
		nonASCII |= c
		i++
	}
	if i >= n {
		return "", &parseError{at: i, what: "the string does not end"}
	}

	buf := make([]byte, 0, (i-from)+32)
	for {
		if i >= n {
			return "", &parseError{at: i, what: "the string does not end"}
		}
		c := s[i]
		if c == '"' {
			buf = append(buf, s[from:i]...)
			if !utf8.Valid(buf) {
				return "", &parseError{at: from, what: "not UTF-8"}
			}
			p.pos = i + 1
			return string(buf), nil
		}
		if c == '\\' {
			buf = append(buf, s[from:i]...)
			if i+1 >= n {
				return "", &parseError{at: i, what: "no such escape"}
			}
			e := s[i+1]
			switch e {
			case '"', '\\', '/':
				buf = append(buf, e)
				i += 2
			case 'n':
				buf = append(buf, '\n')
				i += 2
			case 't':
				buf = append(buf, '\t')
				i += 2
			case 'r':
				buf = append(buf, '\r')
				i += 2
			case 'b':
				buf = append(buf, '\b')
				i += 2
			case 'f':
				buf = append(buf, '\f')
				i += 2
			case 'u':
				code := p.hex4(i + 2)
				if code < 0 {
					return "", &parseError{at: i, what: "a bad \\u escape"}
				}
				var r rune
				if code >= 0xd800 && code < 0xdc00 {
					if i+7 >= n || s[i+6] != '\\' || s[i+7] != 'u' {
						return "", &parseError{at: i, what: "a bad \\u escape"}
					}
					low := p.hex4(i + 8)
					if low < 0xdc00 || low >= 0xe000 {
						return "", &parseError{at: i, what: "a bad \\u escape"}
					}
					r = rune(((code - 0xd800) << 10) + (low - 0xdc00) + 0x10000)
					i += 12
				} else {
					r = rune(code)
					i += 6
				}
				buf = utf8.AppendRune(buf, r)
			default:
				return "", &parseError{at: i, what: "no such escape"}
			}
			from = i
			continue
		}
		if c < 32 {
			return "", &parseError{at: i, what: "a control character in a string"}
		}
		i++
	}
}

func (p *parser) parseNumber() (jval, *parseError) {
	s := p.src
	n := len(s)
	at := p.pos
	i := at

	neg := false
	if i < n && s[i] == '-' {
		neg = true
		i++
	}
	if i >= n {
		return jval{}, &parseError{at: at, what: "not a value"}
	}

	var intVal int64
	intDigits := 0
	isInt := true

	if s[i] == '0' {
		i++
		intDigits = 1
	} else if s[i] >= '1' && s[i] <= '9' {
		for i < n && s[i] >= '0' && s[i] <= '9' {
			if intDigits < 15 {
				intVal = intVal*10 + int64(s[i]-'0')
			}
			intDigits++
			i++
		}
	} else {
		return jval{}, &parseError{at: at, what: "not a value"}
	}

	if i < n && s[i] == '.' {
		isInt = false
		i++
		if i >= n || s[i] < '0' || s[i] > '9' {
			return jval{}, &parseError{at: at, what: "not a value"}
		}
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		isInt = false
		i++
		if i < n && (s[i] == '+' || s[i] == '-') {
			i++
		}
		if i >= n || s[i] < '0' || s[i] > '9' {
			return jval{}, &parseError{at: at, what: "not a value"}
		}
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}

	p.pos = i
	if isInt && intDigits <= 15 {
		if neg {
			return jval{kind: jNum, num: float64(-intVal)}, nil
		}
		return jval{kind: jNum, num: float64(intVal)}, nil
	}
	f, err := strconv.ParseFloat(s[at:i], 64)
	if err != nil {
		return jval{}, &parseError{at: at, what: "not a value"}
	}
	return jval{kind: jNum, num: f}, nil
}

func (p *parser) parseValue(depth int) (jval, *parseError) {
	p.skipSpace()
	s := p.src
	if p.pos >= len(s) {
		return jval{}, &parseError{at: p.pos, what: "not a value"}
	}
	c := s[p.pos]
	switch c {
	case '"':
		str, perr := p.parseString()
		if perr != nil {
			return jval{}, perr
		}
		return jval{kind: jStr, str: str}, nil
	case '[':
		if depth == maxDepth {
			return jval{}, &parseError{at: p.pos, what: "nested too deeply"}
		}
		p.pos++
		p.skipSpace()
		if p.pos < len(s) && s[p.pos] == ']' {
			p.pos++
			return jval{kind: jArr}, nil
		}
		var stack [8]jval
		items := stack[:0]
		for {
			item, perr := p.parseValue(depth + 1)
			if perr != nil {
				return jval{}, perr
			}
			items = append(items, item)
			p.skipSpace()
			if p.pos >= len(s) {
				return jval{}, &parseError{at: p.pos, what: "expected , or ]"}
			}
			d := s[p.pos]
			if d == ',' {
				p.pos++
				continue
			}
			if d == ']' {
				p.pos++
				off := uint32(len(p.doc.vals))
				p.doc.vals = append(p.doc.vals, items...)
				return jval{kind: jArr, off: off, cnt: uint32(len(items))}, nil
			}
			return jval{}, &parseError{at: p.pos, what: "expected , or ]"}
		}
	case '{':
		if depth == maxDepth {
			return jval{}, &parseError{at: p.pos, what: "nested too deeply"}
		}
		p.pos++
		p.skipSpace()
		if p.pos < len(s) && s[p.pos] == '}' {
			p.pos++
			return jval{kind: jObj}, nil
		}
		var stack [4]jfield
		fields := stack[:0]
		for {
			p.skipSpace()
			if p.pos >= len(s) || s[p.pos] != '"' {
				return jval{}, &parseError{at: p.pos, what: "expected a name"}
			}
			name, perr := p.parseString()
			if perr != nil {
				return jval{}, perr
			}
			p.skipSpace()
			if p.pos >= len(s) || s[p.pos] != ':' {
				return jval{}, &parseError{at: p.pos, what: "expected :"}
			}
			p.pos++
			val, perr := p.parseValue(depth + 1)
			if perr != nil {
				return jval{}, perr
			}
			fields = append(fields, jfield{name: name, val: val})
			p.skipSpace()
			if p.pos >= len(s) {
				return jval{}, &parseError{at: p.pos, what: "expected , or }"}
			}
			d := s[p.pos]
			if d == ',' {
				p.pos++
				continue
			}
			if d == '}' {
				p.pos++
				off := uint32(len(p.doc.fields))
				p.doc.fields = append(p.doc.fields, fields...)
				return jval{kind: jObj, off: off, cnt: uint32(len(fields))}, nil
			}
			return jval{}, &parseError{at: p.pos, what: "expected , or }"}
		}
	case 't':
		if p.pos+4 <= len(s) && s[p.pos:p.pos+4] == "true" {
			p.pos += 4
			return jval{kind: jBool, bval: true}, nil
		}
		return jval{}, &parseError{at: p.pos, what: "not a value"}
	case 'f':
		if p.pos+5 <= len(s) && s[p.pos:p.pos+5] == "false" {
			p.pos += 5
			return jval{kind: jBool, bval: false}, nil
		}
		return jval{}, &parseError{at: p.pos, what: "not a value"}
	case 'n':
		if p.pos+4 <= len(s) && s[p.pos:p.pos+4] == "null" {
			p.pos += 4
			return jval{kind: jNull}, nil
		}
		return jval{}, &parseError{at: p.pos, what: "not a value"}
	default:
		return p.parseNumber()
	}
}

func parseJSON(data []byte) (jval, jsonDoc, *parseError) {
	est := len(data) / 24
	p := parser{
		src: string(data),
		doc: jsonDoc{
			vals:   make([]jval, 0, est),
			fields: make([]jfield, 0, est),
		},
	}
	v, perr := p.parseValue(0)
	if perr != nil {
		return jval{}, jsonDoc{}, perr
	}
	p.skipSpace()
	if p.pos != len(p.src) {
		return jval{}, jsonDoc{}, &parseError{at: p.pos, what: "something follows the value"}
	}
	return v, p.doc, nil
}

var vocab = [...]string{
	"titillation", "foamless", "snarler", "multangularness", "Fesapo", "unventurous",
	"esthesioblast", "echeneidoid", "embryoctony", "undilatory", "predisregard", "allergenic",
	"uncloudy", "unforeseeably", "sturniform", "anesthetize", "ametabolia", "angiopathy",
	"sultanaship", "Frenchwise", "cerviconasal", "mercurialness", "glutelin", "venditate",
	"acred", "overblack", "Atik", "puncturer", "pukatea", "suberize",
	"Godfrey", "tetraptote", "lucidness", "tartness", "axfetch", "preacquittal",
	"matris", "hyphenate", "semifabulous", "oppressiveness", "Protococcales", "unpreventive",
	"Cordia", "Wakamba", "leaflike", "dacryoma", "inguinal", "responseless",
	"supplementarily", "emu", "countermeet", "purrer", "Corallinaceae", "speculum",
	"crimpness", "antidetonant", "topeewallah", "fidalgo", "ballant", "utriculose",
	"testata", "beltmaking", "necrotype", "ovistic", "swindlership", "augustal",
	"Titoist", "trisoctahedral", "sequestrator", "sideburns", "paraphrasia", "graminology",
	"unbay", "roofward", "lauder", "subjunctive", "subelongate", "guacimo",
	"cockade", "misgauge", "unexpensive", "chebel", "unpursuing", "kilobar",
	"obsecration", "nacarine", "spirituosity", "exostracism", "archipterygium", "monostrophic",
	"gynecide", "gladden", "throughbred", "groper", "Xenosaurus", "photoetcher",
	"glucosid", "Galtonian", "mesosporic", "theody",
}

var suffixes = [...]string{
	"", "ly", "er", "ic", "al", "ism", "oid", "ous", "ize", "ate", "ness", "ship",
}

func makeTagJson(count int) []byte {
	buf := make([]byte, 0, count*64)
	buf = append(buf, "[\n"...)
	for i := 0; i < count; i++ {
		if i > 0 {
			buf = append(buf, ",\n"...)
		}
		w1 := vocab[(i*17+3)%100]
		w2 := vocab[(i*31+11)%100]
		suf := suffixes[(i/100)%12]
		buf = append(buf, "  {\n    \"tag\": \""...)
		if i%10 == 4 {
			buf = append(buf, w1...)
			buf = append(buf, ' ')
			buf = append(buf, w2...)
		} else {
			buf = append(buf, w1...)
			buf = append(buf, suf...)
		}
		if i%197 == 196 {
			buf = append(buf, "é"...)
		}
		denom := int64(i+1) * int64(i+1)
		pop := 4097 + 4294959000/denom
		buf = append(buf, "\",\n    \"popularity\": "...)
		buf = strconv.AppendInt(buf, pop, 10)
		buf = append(buf, "\n  }"...)
	}
	buf = append(buf, "\n]"...)
	return buf
}

type tagItem struct {
	tag        string
	popularity float64
}

var log2Val = math.Log(2.0)

func parseTags(doc *jsonDoc, root jval) []tagItem {
	if root.kind != jArr {
		return nil
	}
	items := doc.vals[root.off : root.off+root.cnt]
	out := make([]tagItem, len(items))
	for i := range items {
		it := items[i]
		if it.kind != jObj {
			out[i] = tagItem{tag: "", popularity: 12.0}
			continue
		}
		tag := ""
		rawPop := 1.0
		fields := doc.fields[it.off : it.off+it.cnt]
		for j := range fields {
			fld := &fields[j]
			if fld.name == "tag" && fld.val.kind == jStr {
				tag = fld.val.str
			} else if fld.name == "popularity" && fld.val.kind == jNum {
				rawPop = fld.val.num
			}
		}
		out[i] = tagItem{tag: tag, popularity: math.Log(rawPop) / log2Val}
	}
	return out
}

func validateTag(tag string) bool {
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		if c < 32 || c >= 127 {
			return false
		}
	}
	return true
}

func appendRenderedItem(dst []byte, item tagItem) []byte {
	dst = append(dst, ` <a href="http://example.com/tag/`...)
	for i := 0; i < len(item.tag); i++ {
		c := item.tag[i]
		if c == ' ' {
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	dst = append(dst, `" style="font-size: `...)
	dst = strconv.AppendFloat(dst, item.popularity, 'f', 2, 64)
	red := int64(math.Floor(255.0 * (item.popularity - 12.0) / 20.0))
	dst = append(dst, `px; color: rgb(`...)
	dst = strconv.AppendInt(dst, red, 10)
	dst = append(dst, `, 0, 255)">`...)
	dst = append(dst, item.tag...)
	dst = append(dst, "</a> \n"...)
	return dst
}

type cloudOut struct {
	html         []byte
	validCount   int
	skippedCount int
	firstLine    string
}

func makeTagCloud(items []tagItem) cloudOut {
	slices.SortStableFunc(items, func(a, b tagItem) int {
		return cmp.Compare(a.tag, b.tag)
	})
	html := make([]byte, 0, len(items)*128+64)
	html = append(html, `<div class="tagCloud" style="width: 100%">`...)
	validCount := 0
	var firstLine string
	for _, it := range items {
		if !validateTag(it.tag) {
			continue
		}
		start := len(html)
		html = appendRenderedItem(html, it)
		if validCount == 0 {
			firstLine = strings.TrimSpace(string(html[start:]))
		}
		validCount++
	}
	html = append(html, "</div>"...)
	return cloudOut{
		html:         html,
		validCount:   validCount,
		skippedCount: len(items) - validCount,
		firstLine:    firstLine,
	}
}

func hashBytes(b []byte) int64 {
	var h int64 = 17
	for _, c := range b {
		h = (h*31 + int64(c)) & 2147483647
	}
	return h
}

func main() {
	data := makeTagJson(2500)
	var last string
	for n := 0; n < 15; n++ {
		parsed, doc, perr := parseJSON(data)
		if perr != nil {
			fmt.Printf("error at %d: %s\n", perr.at, perr.what)
			return
		}
		cloud := makeTagCloud(parseTags(&doc, parsed))
		h := hashBytes(cloud.html)
		last = fmt.Sprintf(
			"json=%d valid=%d skipped=%d html=%d hash=%d\n%s",
			len(data), cloud.validCount, cloud.skippedCount, len(cloud.html), h, cloud.firstLine,
		)
	}
	fmt.Println(last)
}
