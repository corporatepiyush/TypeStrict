package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type NodeKind uint8

const (
	NodeElem NodeKind = iota
	NodeText
)

// XMLAttr is a pointer-free attribute stored in flat arenas.
type XMLAttr struct {
	NameOff uint32
	NameLen uint32
	ValOff  uint32
	ValLen  uint32
	NameRaw bool
	ValRaw  bool
}

// XMLNode is a pointer-free XML tree node stored in flat arenas.
type XMLNode struct {
	NameOff    uint32
	NameLen    uint32
	AttrStart  uint32
	AttrLen    uint32
	ChildStart uint32
	ChildLen   uint32
	Kind       NodeKind
	NameRaw    bool
}

// XMLDoc holds a complete XML document in pointer-free flat arenas.
type XMLDoc struct {
	src      []byte
	nodes    []XMLNode
	attrs    []XMLAttr
	children []int32
	strBuf   []byte
	root     int32
}

type ParseError struct {
	At   int
	What string
}

var (
	isBlank    [256]bool
	isNameByte [256]bool
	isEscChar  [256]bool
)

func init() {
	isBlank[' '] = true
	isBlank['\n'] = true
	isBlank['\t'] = true
	isBlank['\r'] = true

	for c := 'a'; c <= 'z'; c++ {
		isNameByte[c] = true
	}
	for c := 'A'; c <= 'Z'; c++ {
		isNameByte[c] = true
	}
	for c := '0'; c <= '9'; c++ {
		isNameByte[c] = true
	}
	isNameByte['-'] = true
	isNameByte['_'] = true
	isNameByte['.'] = true
	isNameByte[':'] = true
	for c := 128; c < 256; c++ {
		isNameByte[c] = true
	}

	isEscChar['&'] = true
	isEscChar['<'] = true
	isEscChar['>'] = true
	isEscChar['"'] = true
}

func (d *XMLDoc) internBytes(b []byte) (uint32, uint32) {
	off := uint32(len(d.strBuf))
	d.strBuf = append(d.strBuf, b...)
	return off, uint32(len(b))
}

func (d *XMLDoc) internStr(s string) (uint32, uint32) {
	off := uint32(len(d.strBuf))
	d.strBuf = append(d.strBuf, s...)
	return off, uint32(len(s))
}

func (d *XMLDoc) nodeText(n XMLNode) []byte {
	if n.NameRaw {
		return d.src[n.NameOff : n.NameOff+n.NameLen]
	}
	return d.strBuf[n.NameOff : n.NameOff+n.NameLen]
}

func (d *XMLDoc) attrName(a XMLAttr) []byte {
	if a.NameRaw {
		return d.src[a.NameOff : a.NameOff+a.NameLen]
	}
	return d.strBuf[a.NameOff : a.NameOff+a.NameLen]
}

func (d *XMLDoc) attrVal(a XMLAttr) []byte {
	if a.ValRaw {
		return d.src[a.ValOff : a.ValOff+a.ValLen]
	}
	return d.strBuf[a.ValOff : a.ValOff+a.ValLen]
}

func (d *XMLDoc) addText(off, ln uint32, raw bool) int32 {
	id := int32(len(d.nodes))
	d.nodes = append(d.nodes, XMLNode{
		Kind:    NodeText,
		NameOff: off,
		NameLen: ln,
		NameRaw: raw,
	})
	return id
}

func (d *XMLDoc) addElem(nameOff, nameLen uint32, nameRaw bool, attrs []XMLAttr, children []int32) int32 {
	var attrStart, attrLen uint32
	if len(attrs) > 0 {
		attrStart = uint32(len(d.attrs))
		attrLen = uint32(len(attrs))
		d.attrs = append(d.attrs, attrs...)
	}
	var childStart, childLen uint32
	if len(children) > 0 {
		childStart = uint32(len(d.children))
		childLen = uint32(len(children))
		d.children = append(d.children, children...)
	}
	id := int32(len(d.nodes))
	d.nodes = append(d.nodes, XMLNode{
		Kind:       NodeElem,
		NameOff:    nameOff,
		NameLen:    nameLen,
		NameRaw:    nameRaw,
		AttrStart:  attrStart,
		AttrLen:    attrLen,
		ChildStart: childStart,
		ChildLen:   childLen,
	})
	return id
}

// ---- XML Parser ----

var (
	patCommentClose = []byte("-->")
	patCDataOpen    = []byte("<![CDATA[")
	patCDataClose   = []byte("]]>")
	patPIClose      = []byte("?>")
)

type xmlParser struct {
	data         []byte
	pos          int
	doc          *XMLDoc
	attrScratch  []XMLAttr
	childScratch []int32
	err          ParseError
	hasErr       bool
}

func (p *xmlParser) fail(at int, what string) {
	p.err = ParseError{At: at, What: what}
	p.hasErr = true
}

func (p *xmlParser) skipSpace() {
	data := p.data
	i := p.pos
	n := len(data)
	for i < n && isBlank[data[i]] {
		i++
	}
	p.pos = i
}

func (p *xmlParser) parseName() (uint32, uint32) {
	data := p.data
	n := len(data)
	start := p.pos
	i := start
	for i < n && isNameByte[data[i]] {
		i++
	}
	if i == start {
		p.fail(start, "expected a name")
		return 0, 0
	}
	p.pos = i
	return uint32(start), uint32(i - start)
}

func (p *xmlParser) unescapeSlice(from, to int) (off, ln uint32, raw bool) {
	s := p.data[from:to]
	amp := bytes.IndexByte(s, '&')
	if amp < 0 {
		return uint32(from), uint32(len(s)), true
	}
	doc := p.doc
	bufStart := len(doc.strBuf)
	segStart := 0
	n := len(s)
	for i := amp; i < n; {
		if s[i] != '&' {
			next := bytes.IndexByte(s[i:], '&')
			if next < 0 {
				break
			}
			i += next
		}
		rem := n - i
		if rem >= 4 && s[i+1] == 'l' && s[i+2] == 't' && s[i+3] == ';' {
			doc.strBuf = append(doc.strBuf, s[segStart:i]...)
			doc.strBuf = append(doc.strBuf, '<')
			i += 4
			segStart = i
		} else if rem >= 4 && s[i+1] == 'g' && s[i+2] == 't' && s[i+3] == ';' {
			doc.strBuf = append(doc.strBuf, s[segStart:i]...)
			doc.strBuf = append(doc.strBuf, '>')
			i += 4
			segStart = i
		} else if rem >= 5 && s[i+1] == 'a' && s[i+2] == 'm' && s[i+3] == 'p' && s[i+4] == ';' {
			doc.strBuf = append(doc.strBuf, s[segStart:i]...)
			doc.strBuf = append(doc.strBuf, '&')
			i += 5
			segStart = i
		} else if rem >= 6 && s[i+1] == 'q' && s[i+2] == 'u' && s[i+3] == 'o' && s[i+4] == 't' && s[i+5] == ';' {
			doc.strBuf = append(doc.strBuf, s[segStart:i]...)
			doc.strBuf = append(doc.strBuf, '"')
			i += 6
			segStart = i
		} else if rem >= 6 && s[i+1] == 'a' && s[i+2] == 'p' && s[i+3] == 'o' && s[i+4] == 's' && s[i+5] == ';' {
			doc.strBuf = append(doc.strBuf, s[segStart:i]...)
			doc.strBuf = append(doc.strBuf, '\'')
			i += 6
			segStart = i
		} else {
			i++
		}
	}
	if segStart < n {
		doc.strBuf = append(doc.strBuf, s[segStart:]...)
	}
	return uint32(bufStart), uint32(len(doc.strBuf) - bufStart), false
}

func hasNonBlank(b []byte) bool {
	for _, c := range b {
		if !isBlank[c] {
			return true
		}
	}
	return false
}

func (p *xmlParser) parseElement() int32 {
	data := p.data
	n := len(data)
	p.pos++ // skip '<'
	nameOff, nameLen := p.parseName()
	if p.hasErr {
		return -1
	}
	tagName := data[nameOff : nameOff+nameLen]

	attrBase := len(p.attrScratch)
	for {
		p.skipSpace()
		if p.pos >= n || data[p.pos] == '/' || data[p.pos] == '>' {
			break
		}
		keyOff, keyLen := p.parseName()
		if p.hasErr {
			return -1
		}
		p.skipSpace()
		equals := p.pos
		if equals >= n {
			p.fail(equals, "expected = and a quoted value")
			return -1
		}
		p.pos = equals + 1
		p.skipSpace()
		open := p.pos
		var quote byte
		if open < n {
			quote = data[open]
		}
		if data[equals] != '=' || (quote != '"' && quote != '\'') {
			p.fail(equals, "expected = and a quoted value")
			return -1
		}
		relClose := bytes.IndexByte(data[open+1:], quote)
		if relClose < 0 {
			p.fail(open, "the value does not end")
			return -1
		}
		closeIdx := open + 1 + relClose
		valOff, valLen, valRaw := p.unescapeSlice(open+1, closeIdx)
		p.attrScratch = append(p.attrScratch, XMLAttr{
			NameOff: keyOff,
			NameLen: keyLen,
			NameRaw: true,
			ValOff:  valOff,
			ValLen:  valLen,
			ValRaw:  valRaw,
		})
		p.pos = closeIdx + 1
	}

	if p.pos+1 < n && data[p.pos] == '/' && data[p.pos+1] == '>' {
		p.pos += 2
		id := p.doc.addElem(nameOff, nameLen, true, p.attrScratch[attrBase:], nil)
		p.attrScratch = p.attrScratch[:attrBase]
		return id
	}
	if p.pos >= n || data[p.pos] != '>' {
		p.fail(p.pos, "expected > or />")
		return -1
	}
	p.pos++

	childBase := len(p.childScratch)
	for {
		i := p.pos
		if i >= n {
			p.fail(i, "<"+string(tagName)+"> is never closed")
			return -1
		}
		if data[i] == '<' {
			if i+1 < n && data[i+1] == '/' {
				end := i + 2
				for end < n && isNameByte[data[end]] {
					end++
				}
				found := data[i+2 : end]
				p.pos = end
				p.skipSpace()
				if !bytes.Equal(found, tagName) {
					p.fail(i, "</"+string(found)+"> closes <"+string(tagName)+">")
					return -1
				}
				if p.pos >= n || data[p.pos] != '>' {
					p.fail(p.pos, "expected >")
					return -1
				}
				p.pos++
				id := p.doc.addElem(nameOff, nameLen, true, p.attrScratch[attrBase:], p.childScratch[childBase:])
				p.attrScratch = p.attrScratch[:attrBase]
				p.childScratch = p.childScratch[:childBase]
				return id
			}
			if i+3 < n && data[i+1] == '!' && data[i+2] == '-' && data[i+3] == '-' {
				rel := bytes.Index(data[i:], patCommentClose)
				if rel < 0 {
					p.fail(i, "a comment does not end")
					return -1
				}
				p.pos = i + rel + 3
				continue
			}
			if i+9 <= n && bytes.Equal(data[i:i+9], patCDataOpen) {
				start := i + 9
				rel := bytes.Index(data[start:], patCDataClose)
				if rel < 0 {
					p.fail(start, "CDATA does not end")
					return -1
				}
				tid := p.doc.addText(uint32(start), uint32(rel), true)
				p.childScratch = append(p.childScratch, tid)
				p.pos = start + rel + 3
				continue
			}
			childID := p.parseElement()
			if p.hasErr {
				return -1
			}
			p.childScratch = append(p.childScratch, childID)
			continue
		}

		rel := bytes.IndexByte(data[i:], '<')
		var end int
		if rel < 0 {
			end = n
		} else {
			end = i + rel
		}
		if hasNonBlank(data[i:end]) {
			tOff, tLen, tRaw := p.unescapeSlice(i, end)
			tid := p.doc.addText(tOff, tLen, tRaw)
			p.childScratch = append(p.childScratch, tid)
		}
		p.pos = end
	}
}

func parseXML(data []byte) (*XMLDoc, *ParseError) {
	estNodes := len(data) / 24
	if estNodes < 8 {
		estNodes = 8
	}
	estAttrs := estNodes
	estStr := len(data) / 3
	if len(data) < 128 {
		estAttrs = 8
		estStr = 64
	}
	doc := &XMLDoc{
		src:      data,
		nodes:    make([]XMLNode, 0, estNodes),
		attrs:    make([]XMLAttr, 0, estAttrs),
		children: make([]int32, 0, estNodes),
		strBuf:   make([]byte, 0, estStr),
	}
	p := xmlParser{
		data:         data,
		doc:          doc,
		attrScratch:  make([]XMLAttr, 0, 16),
		childScratch: make([]int32, 0, 64),
	}

	n := len(data)
	for {
		p.skipSpace()
		i := p.pos
		if i+1 < n && data[i] == '<' && data[i+1] == '?' {
			rel := bytes.Index(data[i:], patPIClose)
			if rel < 0 {
				p.pos = 1
			} else {
				p.pos = i + rel + 2
			}
			continue
		}
		if i+3 < n && data[i] == '<' && data[i+1] == '!' && data[i+2] == '-' && data[i+3] == '-' {
			rel := bytes.Index(data[i:], patCommentClose)
			if rel < 0 {
				p.pos = 2
			} else {
				p.pos = i + rel + 3
			}
			continue
		}
		break
	}

	if p.pos >= n || data[p.pos] != '<' {
		return nil, &ParseError{At: p.pos, What: "expected an element"}
	}
	root := p.parseElement()
	if p.hasErr {
		e := p.err
		return nil, &e
	}
	doc.root = root
	return doc, nil
}

// ---- XML Serializer ----

func appendEscaped(dst, s []byte) []byte {
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !isEscChar[c] {
			continue
		}
		if i > start {
			dst = append(dst, s[start:i]...)
		}
		switch c {
		case '&':
			dst = append(dst, "&amp;"...)
		case '<':
			dst = append(dst, "&lt;"...)
		case '>':
			dst = append(dst, "&gt;"...)
		case '"':
			dst = append(dst, "&quot;"...)
		}
		start = i + 1
	}
	if start < len(s) {
		dst = append(dst, s[start:]...)
	}
	return dst
}

func appendXMLNode(dst []byte, doc *XMLDoc, idx int32) []byte {
	n := doc.nodes[idx]
	if n.Kind == NodeText {
		return appendEscaped(dst, doc.nodeText(n))
	}
	name := doc.nodeText(n)
	dst = append(dst, '<')
	dst = append(dst, name...)
	if n.AttrLen > 0 {
		for _, a := range doc.attrs[n.AttrStart : n.AttrStart+n.AttrLen] {
			dst = append(dst, ' ')
			dst = append(dst, doc.attrName(a)...)
			dst = append(dst, '=', '"')
			dst = appendEscaped(dst, doc.attrVal(a))
			dst = append(dst, '"')
		}
	}
	if n.ChildLen == 0 {
		return append(dst, '/', '>')
	}
	dst = append(dst, '>')
	for _, cid := range doc.children[n.ChildStart : n.ChildStart+n.ChildLen] {
		dst = appendXMLNode(dst, doc, cid)
	}
	dst = append(dst, '<', '/')
	dst = append(dst, name...)
	return append(dst, '>')
}

func writeXML(doc *XMLDoc) []byte {
	est := len(doc.nodes) * 26
	if est < 64 {
		est = 64
	}
	return appendXMLNode(make([]byte, 0, est), doc, doc.root)
}

// ---- Catalogue Construction & Query ----

func buildCatalogue(n int) *XMLDoc {
	doc := &XMLDoc{
		nodes:    make([]XMLNode, 0, n*6+1),
		attrs:    make([]XMLAttr, 0, n*4),
		children: make([]int32, 0, n*6),
		strBuf:   make([]byte, 0, n*56),
	}

	tagCatalogueOff, tagCatalogueLen := doc.internStr("catalogue")
	tagBookOff, tagBookLen := doc.internStr("book")
	tagTitleOff, tagTitleLen := doc.internStr("title")
	tagPriceOff, tagPriceLen := doc.internStr("price")
	tagStockOff, tagStockLen := doc.internStr("stock")

	aIDOff, aIDLen := doc.internStr("id")
	aYearOff, aYearLen := doc.internStr("year")
	aGenreOff, aGenreLen := doc.internStr("genre")
	aCountOff, aCountLen := doc.internStr("count")

	gLogicOff, gLogicLen := doc.internStr("logic")
	gSysOff, gSysLen := doc.internStr("systems")
	gFicOff, gFicLen := doc.internStr("fiction")

	var yearOffs [40]uint32
	var yearLens [40]uint32
	for y := 0; y < 40; y++ {
		yearOffs[y], yearLens[y] = doc.internStr(strconv.Itoa(y + 1985))
	}
	var priceOffs [90]uint32
	var priceLens [90]uint32
	for p := 0; p < 90; p++ {
		priceOffs[p], priceLens[p] = doc.internStr(strconv.Itoa(p + 10))
	}
	var countOffs [7]uint32
	var countLens [7]uint32
	for c := 0; c < 7; c++ {
		countOffs[c], countLens[c] = doc.internStr(strconv.Itoa(c))
	}

	books := make([]int32, n)
	var tmp [64]byte
	var bookAttrs [3]XMLAttr
	var stockAttrs [1]XMLAttr
	var leafChild [1]int32
	var bookChildren [3]int32

	for i := 0; i < n; i++ {
		idBuf := append(tmp[:0], 'b')
		idBuf = strconv.AppendInt(idBuf, int64(i), 10)
		idOff, idLen := doc.internBytes(idBuf)

		var gOff, gLen uint32
		switch i % 4 {
		case 0:
			gOff, gLen = gLogicOff, gLogicLen
		case 1:
			gOff, gLen = gSysOff, gSysLen
		default:
			gOff, gLen = gFicOff, gFicLen
		}

		y := i % 40
		bookAttrs[0] = XMLAttr{NameOff: aIDOff, NameLen: aIDLen, ValOff: idOff, ValLen: idLen}
		bookAttrs[1] = XMLAttr{NameOff: aYearOff, NameLen: aYearLen, ValOff: yearOffs[y], ValLen: yearLens[y]}
		bookAttrs[2] = XMLAttr{NameOff: aGenreOff, NameLen: aGenreLen, ValOff: gOff, ValLen: gLen}

		tBuf := append(tmp[:0], "Volume "...)
		tBuf = strconv.AppendInt(tBuf, int64(i), 10)
		tBuf = append(tBuf, ` <of> "many" & more`...)
		tOff, tLen := doc.internBytes(tBuf)
		leafChild[0] = doc.addText(tOff, tLen, false)
		titleID := doc.addElem(tagTitleOff, tagTitleLen, false, nil, leafChild[:])

		pr := i % 90
		leafChild[0] = doc.addText(priceOffs[pr], priceLens[pr], false)
		priceID := doc.addElem(tagPriceOff, tagPriceLen, false, nil, leafChild[:])

		ct := i % 7
		stockAttrs[0] = XMLAttr{NameOff: aCountOff, NameLen: aCountLen, ValOff: countOffs[ct], ValLen: countLens[ct]}
		stockID := doc.addElem(tagStockOff, tagStockLen, false, stockAttrs[:], nil)

		bookChildren[0] = titleID
		bookChildren[1] = priceID
		bookChildren[2] = stockID
		books[i] = doc.addElem(tagBookOff, tagBookLen, false, bookAttrs[:], bookChildren[:])
	}

	doc.root = doc.addElem(tagCatalogueOff, tagCatalogueLen, false, nil, books)
	return doc
}

func parseIntBytes(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	neg := false
	i := 0
	if b[0] == '-' {
		neg = true
		i = 1
		if i >= len(b) {
			return 0
		}
	}
	v := 0
	for ; i < len(b); i++ {
		c := b[i]
		if c < '0' || c > '9' {
			return 0
		}
		v = v*10 + int(c-'0')
	}
	if neg {
		return -v
	}
	return v
}

var (
	nameGenre = []byte("genre")
	namePrice = []byte("price")
	nameStock = []byte("stock")
	nameCount = []byte("count")
)

func attrOfBytes(doc *XMLDoc, node XMLNode, name []byte) []byte {
	if node.Kind != NodeElem || node.AttrLen == 0 {
		return nil
	}
	for _, a := range doc.attrs[node.AttrStart : node.AttrStart+node.AttrLen] {
		if bytes.Equal(doc.attrName(a), name) {
			return doc.attrVal(a)
		}
	}
	return nil
}

func textOfNode(doc *XMLDoc, idx int32, scratch *[]byte) []byte {
	n := doc.nodes[idx]
	if n.Kind == NodeText {
		return doc.nodeText(n)
	}
	if n.ChildLen == 1 {
		c := doc.nodes[doc.children[n.ChildStart]]
		if c.Kind == NodeText {
			return doc.nodeText(c)
		}
	}
	*scratch = (*scratch)[:0]
	var collect func(int32)
	collect = func(id int32) {
		cur := doc.nodes[id]
		if cur.Kind == NodeText {
			*scratch = append(*scratch, doc.nodeText(cur)...)
			return
		}
		for _, cid := range doc.children[cur.ChildStart : cur.ChildStart+cur.ChildLen] {
			collect(cid)
		}
	}
	collect(idx)
	return *scratch
}

func queryCatalogue(doc *XMLDoc) string {
	root := doc.nodes[doc.root]
	totals := make(map[string]*int, 8)
	var scratch []byte

	for _, bid := range doc.children[root.ChildStart : root.ChildStart+root.ChildLen] {
		book := doc.nodes[bid]
		genre := attrOfBytes(doc, book, nameGenre)
		var price, count int
		if book.Kind == NodeElem && book.ChildLen > 0 {
			for _, cid := range doc.children[book.ChildStart : book.ChildStart+book.ChildLen] {
				ch := doc.nodes[cid]
				if ch.Kind != NodeElem {
					continue
				}
				cname := doc.nodeText(ch)
				if bytes.Equal(cname, namePrice) {
					price = parseIntBytes(textOfNode(doc, cid, &scratch))
				} else if bytes.Equal(cname, nameStock) {
					count = parseIntBytes(attrOfBytes(doc, ch, nameCount))
				}
			}
		}
		if ptr, ok := totals[string(genre)]; ok {
			*ptr += price * count
		} else {
			v := price * count
			totals[string(genre)] = &v
		}
	}

	keys := make([]string, 0, len(totals))
	for k := range totals {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	out := make([]byte, 0, 64)
	for i, k := range keys {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, k...)
		out = append(out, '=')
		out = strconv.AppendInt(out, int64(*totals[k]), 10)
	}
	return string(out)
}

func runTrial(source string) string {
	doc, err := parseXML([]byte(source))
	if err != nil {
		return fmt.Sprintf("at %d: %s", err.At, err.What)
	}
	return "ok " + string(writeXML(doc))
}

func main() {
	data := writeXML(buildCatalogue(6000))
	var last string
	for r := 0; r < 3; r++ {
		doc, err := parseXML(data)
		if err != nil {
			last = fmt.Sprintf("error at %d: %s", err.At, err.What)
			break
		}
		again := writeXML(doc)
		books := int(doc.nodes[doc.root].ChildLen)
		last = fmt.Sprintf("books=%d %s same=%t", books, queryCatalogue(doc), bytes.Equal(again, data))
	}

	trials := []string{
		`<?xml version="1.0"?><!-- c --><a x='1'><b/>t &amp; u<![CDATA[<raw>]]></a>`,
		`<a><b></a></b>`,
		`<a>`,
		`<a x=1/>`,
		`<a x="1/>`,
		`plain`,
		`<a><!-- </a>`,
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
