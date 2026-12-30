package main

import (
	"bytes"
	"fmt"
	"math"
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

func (d *jsonDoc) arr(items ...jval) jval {
	off := uint32(len(d.vals))
	d.vals = append(d.vals, items...)
	return jval{kind: jArr, off: off, cnt: uint32(len(items))}
}

func (d *jsonDoc) obj(fields ...jfield) jval {
	off := uint32(len(d.fields))
	d.fields = append(d.fields, fields...)
	return jval{kind: jObj, off: off, cnt: uint32(len(fields))}
}

func jNul() jval        { return jval{kind: jNull} }
func jB(v bool) jval    { return jval{kind: jBool, bval: v} }
func jN(v float64) jval { return jval{kind: jNum, num: v} }
func jI(v int) jval     { return jval{kind: jNum, num: float64(v)} }
func jS(v string) jval  { return jval{kind: jStr, str: v} }
func jf(name string, v jval) jfield {
	return jfield{name: name, val: v}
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
			if intVal == 0 {
				return jval{kind: jNum, num: math.Copysign(0, -1)}, nil
			}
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
		var stack [8]jfield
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

const hexChars = "0123456789abcdef"

func appendQuoted(dst []byte, s string) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' || c == '\\' || c < 32 {
			dst = append(dst, s[start:i]...)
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
				dst = append(dst, '\\', 'u', '0', '0', hexChars[c>>4], hexChars[c&0x0f])
			}
			start = i + 1
		}
	}
	dst = append(dst, s[start:]...)
	return append(dst, '"')
}

func appendJSON(dst []byte, doc *jsonDoc, v jval) []byte {
	switch v.kind {
	case jNull:
		return append(dst, "null"...)
	case jBool:
		if v.bval {
			return append(dst, "true"...)
		}
		return append(dst, "false"...)
	case jNum:
		f := v.num
		if f == 0 {
			return append(dst, '0')
		}
		if f >= -1e15 && f <= 1e15 {
			iv := int64(f)
			if float64(iv) == f {
				return strconv.AppendInt(dst, iv, 10)
			}
		}
		abs := math.Abs(f)
		var fmtByte byte = 'f'
		if abs < 1e-6 || abs >= 1e21 {
			fmtByte = 'e'
		}
		return strconv.AppendFloat(dst, f, fmtByte, -1, 64)
	case jStr:
		return appendQuoted(dst, v.str)
	case jArr:
		dst = append(dst, '[')
		items := doc.vals[v.off : v.off+v.cnt]
		for i := range items {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendJSON(dst, doc, items[i])
		}
		return append(dst, ']')
	case jObj:
		dst = append(dst, '{')
		fields := doc.fields[v.off : v.off+v.cnt]
		for i := range fields {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendQuoted(dst, fields[i].name)
			dst = append(dst, ':')
			dst = appendJSON(dst, doc, fields[i].val)
		}
		return append(dst, '}')
	default:
		return dst
	}
}

func writeJSON(doc *jsonDoc, root jval, capHint int) []byte {
	return appendJSON(make([]byte, 0, capHint), doc, root)
}

var cssPropNames = [...]string{
	"color", "direction", "display", "font-family", "font-feature-settings", "font-optical-sizing",
	"font-size", "font-stretch", "font-style", "font-synthesis", "font-variant-alternates",
	"font-variant-caps", "font-variant-east-asian", "font-variant-ligatures", "font-variant-numeric",
	"font-variant-position", "font-variation-settings", "font-weight", "text-rendering", "writing-mode",
	"zoom", "-webkit-font-kerning", "-webkit-font-smoothing", "-webkit-locale", "-webkit-text-orientation",
	"-webkit-text-size-adjust", "-webkit-text-zoom", "align-content", "align-items", "align-self",
	"alignment-baseline", "all", "alt", "animation", "animation-delay", "animation-direction",
	"animation-duration", "animation-fill-mode", "animation-iteration-count", "animation-name",
	"background-color", "border-radius", "box-shadow", "clip-path", "grid-template-columns",
	"justify-content", "letter-spacing", "line-height", "margin", "opacity", "overflow", "padding",
	"position", "transform", "transition", "visibility", "white-space", "width", "height", "z-index",
}

func initCommands(doc *jsonDoc) []jval {
	cssProps := make([]jval, len(cssPropNames))
	for i, n := range cssPropNames {
		cssProps[i] = doc.obj(jf("name", jS(n)))
	}
	return []jval{
		doc.obj(jf("id", jI(1)), jf("method", jS("Inspector.enable"))),
		doc.obj(jf("id", jI(2)), jf("method", jS("CSS.getSupportedCSSProperties"))),
		doc.obj(jf("id", jI(3)), jf("method", jS("CSS.getSupportedSystemFontFamilyNames"))),
		doc.obj(jf("id", jI(4)), jf("method", jS("Page.enable"))),
		doc.obj(jf("id", jI(5)), jf("method", jS("Page.getResourceTree"))),
		doc.obj(jf("id", jI(6)), jf("method", jS("Network.enable"))),
		doc.obj(jf("id", jI(7)), jf("method", jS("DOMStorage.enable"))),
		doc.obj(jf("id", jI(8)), jf("method", jS("CSS.enable"))),
		doc.obj(jf("id", jI(9)), jf("method", jS("Runtime.enable"))),
		doc.obj(jf("id", jI(10)), jf("method", jS("Heap.enable"))),
		doc.obj(jf("id", jI(11)), jf("method", jS("Timeline.setInstruments")),
			jf("params", doc.obj(jf("instruments", doc.arr(jS("Timeline"), jS("ScriptProfiler")))))),
		doc.obj(jf("id", jI(12)), jf("method", jS("Debugger.enable"))),
		doc.obj(jf("id", jI(13)), jf("method", jS("Debugger.setAsyncStackTraceDepth")),
			jf("params", doc.obj(jf("depth", jI(200))))),
		doc.obj(jf("id", jI(14)), jf("method", jS("Debugger.setBreakpointByUrl")),
			jf("params", doc.obj(
				jf("lineNumber", jI(11)),
				jf("url", jS("file:///Volumes/Data/test.js")),
				jf("columnNumber", jI(0)),
				jf("options", doc.obj(
					jf("condition", jS("")),
					jf("ignoreCount", jI(0)),
					jf("actions", doc.arr()),
					jf("autoContinue", jB(false)),
				)),
			))),
		doc.obj(jf("id", jI(15)), jf("method", jS("Inspector.initialized"))),
		doc.obj(jf("result", doc.obj(jf("cssProperties", doc.arr(cssProps...)))), jf("id", jI(2))),
	}
}

func domLeaf(doc *jsonDoc, id int, tag, cls, label string) jval {
	return doc.obj(
		jf("nodeId", jI(id)),
		jf("nodeType", jI(1)),
		jf("nodeName", jS(strings.ToUpper(tag))),
		jf("localName", jS(tag)),
		jf("nodeValue", jS("")),
		jf("childNodeCount", jI(1)),
		jf("attributes", doc.arr(jS("class"), jS(cls), jS("data-id"), jS(strconv.Itoa(id)))),
		jf("children", doc.arr(doc.obj(
			jf("nodeId", jI(id+1000)),
			jf("nodeType", jI(3)),
			jf("nodeName", jS("#text")),
			jf("localName", jS("")),
			jf("nodeValue", jS(label)),
		))),
	)
}

func domRootMessage(doc *jsonDoc) jval {
	items := make([]jval, 24)
	for i := 0; i < 24; i++ {
		cls := "active"
		if i%3 == 0 {
			cls = "completed"
		}
		items[i] = doc.obj(
			jf("nodeId", jI(100+i*3)),
			jf("nodeType", jI(1)),
			jf("nodeName", jS("LI")),
			jf("localName", jS("li")),
			jf("nodeValue", jS("")),
			jf("childNodeCount", jI(2)),
			jf("attributes", doc.arr(jS("class"), jS(cls))),
			jf("children", doc.arr(
				domLeaf(doc, 101+i*3, "label", "todo-label", "Something to do "+strconv.Itoa(i)),
				domLeaf(doc, 102+i*3, "button", "destroy", "x"),
			)),
		)
	}
	return doc.obj(
		jf("result", doc.obj(jf("root", doc.obj(
			jf("nodeId", jI(1)),
			jf("nodeType", jI(9)),
			jf("nodeName", jS("#document")),
			jf("localName", jS("")),
			jf("nodeValue", jS("")),
			jf("childNodeCount", jI(2)),
			jf("children", doc.arr(
				doc.obj(jf("nodeId", jI(2)), jf("nodeType", jI(10)), jf("nodeName", jS("html")), jf("publicId", jS("")), jf("systemId", jS(""))),
				doc.obj(
					jf("nodeId", jI(3)), jf("nodeType", jI(1)), jf("nodeName", jS("HTML")), jf("localName", jS("html")),
					jf("nodeValue", jS("")), jf("childNodeCount", jI(2)), jf("attributes", doc.arr()),
					jf("children", doc.arr(
						doc.obj(jf("nodeId", jI(4)), jf("nodeType", jI(1)), jf("nodeName", jS("HEAD")), jf("localName", jS("head")), jf("childNodeCount", jI(4)), jf("attributes", doc.arr())),
						doc.obj(
							jf("nodeId", jI(5)), jf("nodeType", jI(1)), jf("nodeName", jS("BODY")), jf("localName", jS("body")),
							jf("childNodeCount", jI(24)), jf("attributes", doc.arr(jS("class"), jS("learn-bar"))),
							jf("children", doc.arr(items...)),
						),
					)),
				),
			)),
		)))),
		jf("id", jI(34)),
	)
}

var resourcePaths = [...]string{
	"todomvc/vanilla-examples/vanillajs/index.html",
	"todomvc/vanilla-examples/vanillajs/js/app.js",
	"todomvc/vanilla-examples/vanillajs/js/controller.js",
	"todomvc/vanilla-examples/vanillajs/js/model.js",
	"todomvc/vanilla-examples/vanillajs/js/store.js",
	"todomvc/vanilla-examples/vanillajs/js/view.js",
	"todomvc/architecture-examples/react/build/bundle.js",
	"todomvc/architecture-examples/emberjs/assets/app.js",
}

func appendNetworkMessages(doc *jsonDoc, dst []jval, n int) []jval {
	for i := 0; i < n; i++ {
		path := resourcePaths[i%8]
		url := "https://browserbench.org/Speedometer2.0/resources/" + path
		reqID := "0." + strconv.Itoa(i+5)
		ts := 19.0 + float64(i%128)/64.0
		req := doc.obj(
			jf("method", jS("Network.requestWillBeSent")),
			jf("params", doc.obj(
				jf("requestId", jS(reqID)),
				jf("frameId", jS("0.3")),
				jf("loaderId", jS(reqID)),
				jf("documentURL", jS(url)),
				jf("request", doc.obj(
					jf("url", jS(url)),
					jf("method", jS("GET")),
					jf("headers", doc.obj(
						jf("Referer", jS("https://browserbench.org/Speedometer2.0/InteractiveRunner.html")),
						jf("Accept", jS("text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")),
						jf("User-Agent", jS("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_13_3) AppleWebKit/605.1.15")),
					)),
				)),
				jf("timestamp", jN(ts)),
			)),
		)
		resType := "Script"
		ct := "application/javascript"
		if i%6 == 0 {
			resType = "Document"
			ct = "text/html; charset=UTF-8"
		}
		resp := doc.obj(
			jf("method", jS("Network.responseReceived")),
			jf("params", doc.obj(
				jf("requestId", jS(reqID)),
				jf("frameId", jS("0.3")),
				jf("loaderId", jS(reqID)),
				jf("timestamp", jN(ts+0.015625)),
				jf("type", jS(resType)),
				jf("response", doc.obj(
					jf("url", jS(url)),
					jf("status", jI(200)),
					jf("statusText", jS("OK")),
					jf("headers", doc.obj(
						jf("Content-Type", jS(ct)),
						jf("ETag", jS("\"859-5574fd34"+strconv.Itoa(i)+"\"")),
						jf("Content-Length", jS(strconv.Itoa(2048+i*137))),
						jf("Connection", jS("Keep-Alive")),
					)),
					jf("fromDiskCache", jB(i%4 == 0)),
				)),
			)),
		)
		dst = append(dst, req, resp)
	}
	return dst
}

func appendDebuggerMessages(doc *jsonDoc, dst []jval, n int) []jval {
	for i := 0; i < n; i++ {
		srcMap := jNul()
		if i%7 != 0 {
			srcMap = jS("bundle." + strconv.Itoa(i) + ".js.map")
		}
		dst = append(dst, doc.obj(
			jf("method", jS("Debugger.scriptParsed")),
			jf("params", doc.obj(
				jf("scriptId", jS(strconv.Itoa(i+1))),
				jf("url", jS("https://browserbench.org/Speedometer2.0/resources/"+resourcePaths[i%8])),
				jf("startLine", jI(0)),
				jf("startColumn", jI(0)),
				jf("endLine", jI(60+(i*37)%520)),
				jf("endColumn", jI(1+(i*13)%80)),
				jf("isContentScript", jB(i%5 == 0)),
				jf("sourceMapURL", srcMap),
			)),
		))
	}
	return dst
}

func appendTimelineMessages(doc *jsonDoc, dst []jval, n int) []jval {
	for i := 0; i < n; i++ {
		baseT := 18.0 + float64(i)/32.0
		x := 100 + (i*19)%900
		y := 80 + (i*23)%500
		paintChild := func(k int) jval {
			var typ string
			var data jval
			if k == 0 {
				typ = "RecalculateStyles"
				data = doc.obj(jf("elementCount", jI(12+i%40)), jf("dirty", jB(true)))
			} else if k == 1 {
				typ = "Layout"
				data = doc.obj(jf("elementCount", jI(12+i%40)), jf("dirty", jB(true)))
			} else {
				typ = "Paint"
				data = doc.obj(jf("clip", doc.arr(jI(x), jI(y), jI(x+64), jI(y), jI(x+64), jI(y+26), jI(x), jI(y+26))))
			}
			return doc.obj(
				jf("startTime", jN(baseT+float64(k+1)/1024.0)),
				jf("endTime", jN(baseT+float64(k+2)/1024.0)),
				jf("frameId", jS("0.1")),
				jf("type", jS(typ)),
				jf("data", data),
				jf("children", doc.arr()),
			)
		}
		dst = append(dst, doc.obj(
			jf("method", jS("Timeline.eventRecorded")),
			jf("params", doc.obj(jf("record", doc.obj(
				jf("startTime", jN(baseT)),
				jf("endTime", jN(baseT+0.0078125)),
				jf("frameId", jS("0.1")),
				jf("type", jS("Composite")),
				jf("data", doc.obj()),
				jf("children", doc.arr(paintChild(0), paintChild(1), paintChild(2))),
			)))),
		))
	}
	return dst
}

func appendHeapMessages(doc *jsonDoc, dst []jval, n int) []jval {
	for i := 0; i < n; i++ {
		typ := "partial"
		if i%3 == 0 {
			typ = "full"
		}
		dst = append(dst, doc.obj(
			jf("method", jS("Heap.garbageCollected")),
			jf("params", doc.obj(jf("collection", doc.obj(
				jf("type", jS(typ)),
				jf("startTime", jN(20.0+float64(i)/16.0)),
				jf("endTime", jN(20.0+float64(i)/16.0+0.00390625)),
				jf("extra", jNul()),
			)))),
		))
	}
	return dst
}

var frameNames = [...]string{
	"removeChild", "_removeFrame", "_finalize", "step", "runAllSteps", "bound ", "resolve", "then",
}

func profilerCompleteMessage(doc *jsonDoc, sampleCount int) jval {
	traces := make([]jval, sampleCount)
	var fbuf [6]jfield
	for i := 0; i < sampleCount; i++ {
		frames := make([]jval, 6)
		for k := 0; k < 6; k++ {
			fnIdx := (i + k) % 8
			nativeFrame := fnIdx == 0 || fnIdx == 5
			line := -1
			col := -1
			srcID := "-1"
			url := ""
			if !nativeFrame {
				line = 10 + ((i*7 + k*41) % 280)
				col = 4 + ((i*11 + k*17) % 72)
				srcID = "7"
				url = "https://browserbench.org/Speedometer2.0/resources/benchmark-runner.js"
			}
			fields := fbuf[:0]
			fields = append(fields,
				jf("sourceID", jS(srcID)),
				jf("name", jS(frameNames[fnIdx])),
				jf("line", jI(line)),
				jf("column", jI(col)),
				jf("url", jS(url)),
			)
			if !nativeFrame {
				fields = append(fields, jf("expressionLocation", doc.obj(jf("line", jI(line+1)), jf("column", jI(col+3)))))
			}
			frames[k] = doc.obj(fields...)
		}
		traces[i] = doc.obj(
			jf("timestamp", jN(19.5+float64(i)/128.0)),
			jf("stackFrames", doc.arr(frames...)),
		)
	}
	return doc.obj(
		jf("method", jS("ScriptProfiler.trackingComplete")),
		jf("params", doc.obj(jf("samples", doc.obj(jf("stackTraces", doc.arr(traces...)))))),
	)
}

func buildInspectorPayload() (jval, jsonDoc) {
	doc := jsonDoc{
		vals:   make([]jval, 0, 4096),
		fields: make([]jfield, 0, 16384),
	}
	all := make([]jval, 0, 218)
	all = append(all, initCommands(&doc)...)
	all = append(all, domRootMessage(&doc))
	all = appendNetworkMessages(&doc, all, 40)
	all = appendDebuggerMessages(&doc, all, 40)
	all = appendTimelineMessages(&doc, all, 60)
	all = appendHeapMessages(&doc, all, 20)
	all = append(all, profilerCompleteMessage(&doc, 240))
	return doc.arr(all...), doc
}

type stats struct {
	values   int
	objects  int
	arrays   int
	strings  int
	numbers  int
	bools    int
	nulls    int
	letters  int
	numSum   float64
	methods  int
	exprLocs int
}

func collectStats(s *stats, doc *jsonDoc, v jval) {
	s.values++
	switch v.kind {
	case jNull:
		s.nulls++
	case jBool:
		s.bools++
	case jNum:
		s.numbers++
		s.numSum += v.num
	case jStr:
		s.strings++
		s.letters += len(v.str)
	case jArr:
		s.arrays++
		items := doc.vals[v.off : v.off+v.cnt]
		for i := range items {
			collectStats(s, doc, items[i])
		}
	case jObj:
		s.objects++
		fields := doc.fields[v.off : v.off+v.cnt]
		for i := range fields {
			fld := &fields[i]
			if fld.name == "method" {
				s.methods++
			} else if fld.name == "expressionLocation" {
				s.exprLocs++
			}
			collectStats(s, doc, fld.val)
		}
	}
}

func main() {
	root, doc := buildInspectorPayload()
	data := writeJSON(&doc, root, 360000)

	var last string
	for n := 0; n < 6; n++ {
		parsed, pdoc, perr := parseJSON(data)
		if perr != nil {
			fmt.Printf("error at %d: %s\n", perr.at, perr.what)
			return
		}
		var s stats
		collectStats(&s, &pdoc, parsed)
		again := writeJSON(&pdoc, parsed, len(data))
		same := bytes.Equal(again, data)
		last = fmt.Sprintf(
			"bytes=%d values=%d obj=%d arr=%d str=%d num=%d bool=%d null=%d letters=%d sum=%.4f methods=%d exprLocs=%d same=%t",
			len(data), s.values, s.objects, s.arrays, s.strings, s.numbers,
			s.bools, s.nulls, s.letters, s.numSum, s.methods, s.exprLocs, same,
		)
	}
	fmt.Println(last)
}
