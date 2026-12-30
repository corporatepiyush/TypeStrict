package main

import (
	"fmt"
	"strconv"
)

const (
	kindNum uint8 = iota
	kindStr
	kindArr
	kindObj
)

type jsonNode struct {
	num   int64
	off   int32 // byte offset in strBuf (str) or start index in elems/fields (arr/obj)
	count int32 // byte len (str) or element/field count (arr/obj)
	kind  uint8
}

type jsonField struct {
	nameOff int32
	nameLen int32
	val     int32
}

type jsonArena struct {
	nodes      []jsonNode
	elems      []int32
	fields     []jsonField
	strBuf     []byte
	elemStack  []int32
	fieldStack []jsonField
}

func (a *jsonArena) reset() {
	a.nodes = a.nodes[:0]
	a.elems = a.elems[:0]
	a.fields = a.fields[:0]
	a.strBuf = a.strBuf[:0]
	a.elemStack = a.elemStack[:0]
	a.fieldStack = a.fieldStack[:0]
}

func (a *jsonArena) addStrBytes(s []byte) (int32, int32) {
	off := int32(len(a.strBuf))
	a.strBuf = append(a.strBuf, s...)
	return off, int32(len(s))
}

func (a *jsonArena) addStr(s string) (int32, int32) {
	off := int32(len(a.strBuf))
	a.strBuf = append(a.strBuf, s...)
	return off, int32(len(s))
}

func (a *jsonArena) numNode(v int64) int32 {
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, jsonNode{num: v, kind: kindNum})
	return id
}

func (a *jsonArena) strNode(off, length int32) int32 {
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, jsonNode{off: off, count: length, kind: kindStr})
	return id
}

func (a *jsonArena) buildDoc(n int) int32 {
	a.reset()
	idOff, idLen := a.addStr("id")
	nameOff, nameLen := a.addStr("name")
	tagsOff, tagsLen := a.addStr("tags")
	aOff, aLen := a.addStr("a")
	bOff, bLen := a.addStr("b")

	// Reserve the first n slots in a.elems for the root array's children.
	if cap(a.elems) < n {
		a.elems = make([]int32, n)
	} else {
		a.elems = a.elems[:n]
	}

	for i := 0; i < n; i++ {
		i64 := int64(i)
		vID := a.numNode(i64)

		sOff := int32(len(a.strBuf))
		a.strBuf = append(a.strBuf, "item "...)
		a.strBuf = strconv.AppendInt(a.strBuf, i64, 10)
		sLen := int32(len(a.strBuf)) - sOff
		vName := a.strNode(sOff, sLen)

		t0 := a.strNode(aOff, aLen)
		t1 := a.strNode(bOff, bLen)
		t2 := a.numNode(i64 * i64)
		arrStart := int32(len(a.elems))
		a.elems = append(a.elems, t0, t1, t2)
		vTags := int32(len(a.nodes))
		a.nodes = append(a.nodes, jsonNode{off: arrStart, count: 3, kind: kindArr})

		fStart := int32(len(a.fields))
		a.fields = append(a.fields,
			jsonField{nameOff: idOff, nameLen: idLen, val: vID},
			jsonField{nameOff: nameOff, nameLen: nameLen, val: vName},
			jsonField{nameOff: tagsOff, nameLen: tagsLen, val: vTags},
		)
		objID := int32(len(a.nodes))
		a.nodes = append(a.nodes, jsonNode{off: fStart, count: 3, kind: kindObj})
		a.elems[i] = objID
	}

	rootID := int32(len(a.nodes))
	a.nodes = append(a.nodes, jsonNode{off: 0, count: int32(n), kind: kindArr})
	return rootID
}

func (a *jsonArena) writeNode(buf []byte, id int32) []byte {
	n := a.nodes[id]
	switch n.kind {
	case kindNum:
		return strconv.AppendInt(buf, n.num, 10)
	case kindStr:
		buf = append(buf, '"')
		buf = append(buf, a.strBuf[n.off:n.off+n.count]...)
		return append(buf, '"')
	case kindArr:
		buf = append(buf, '[')
		elems := a.elems[n.off : n.off+n.count]
		for i, child := range elems {
			if i > 0 {
				buf = append(buf, ',')
			}
			buf = a.writeNode(buf, child)
		}
		return append(buf, ']')
	default:
		buf = append(buf, '{')
		fields := a.fields[n.off : n.off+n.count]
		for i, f := range fields {
			if i > 0 {
				buf = append(buf, ',')
			}
			buf = append(buf, '"')
			buf = append(buf, a.strBuf[f.nameOff:f.nameOff+f.nameLen]...)
			buf = append(buf, '"', ':')
			buf = a.writeNode(buf, f.val)
		}
		return append(buf, '}')
	}
}

type parser struct {
	arena *jsonArena
	src   []byte
	pos   int
}

func (p *parser) parseVal() int32 {
	src := p.src
	c := src[p.pos]
	if c == '"' {
		start := p.pos + 1
		e := start
		for src[e] != '"' {
			e++
		}
		p.pos = e + 1
		off, length := p.arena.addStrBytes(src[start:e])
		return p.arena.strNode(off, length)
	}
	if c == '[' {
		p.pos++
		a := p.arena
		base := len(a.elemStack)
		for src[p.pos] != ']' {
			if src[p.pos] == ',' {
				p.pos++
				continue
			}
			a.elemStack = append(a.elemStack, p.parseVal())
		}
		p.pos++
		start := int32(len(a.elems))
		count := int32(len(a.elemStack) - base)
		a.elems = append(a.elems, a.elemStack[base:]...)
		a.elemStack = a.elemStack[:base]
		id := int32(len(a.nodes))
		a.nodes = append(a.nodes, jsonNode{off: start, count: count, kind: kindArr})
		return id
	}
	if c == '{' {
		p.pos++
		a := p.arena
		base := len(a.fieldStack)
		for src[p.pos] != '}' {
			if src[p.pos] == ',' {
				p.pos++
				continue
			}
			start := p.pos + 1
			e := start
			for src[e] != '"' {
				e++
			}
			nameOff, nameLen := a.addStrBytes(src[start:e])
			p.pos = e + 2 // skip closing '"' and ':'
			val := p.parseVal()
			a.fieldStack = append(a.fieldStack, jsonField{nameOff: nameOff, nameLen: nameLen, val: val})
		}
		p.pos++
		start := int32(len(a.fields))
		count := int32(len(a.fieldStack) - base)
		a.fields = append(a.fields, a.fieldStack[base:]...)
		a.fieldStack = a.fieldStack[:base]
		id := int32(len(a.nodes))
		a.nodes = append(a.nodes, jsonNode{off: start, count: count, kind: kindObj})
		return id
	}
	var v int64
	i := p.pos
	for i < len(src) {
		d := src[i] - '0'
		if d > 9 {
			break
		}
		v = v*10 + int64(d)
		i++
	}
	p.pos = i
	return p.arena.numNode(v)
}

func (a *jsonArena) total(id int32) int64 {
	n := a.nodes[id]
	switch n.kind {
	case kindNum:
		return n.num
	case kindStr:
		return int64(n.count)
	case kindArr:
		var sum int64
		for _, child := range a.elems[n.off : n.off+n.count] {
			sum += a.total(child)
		}
		return sum
	default:
		var sum int64
		for _, f := range a.fields[n.off : n.off+n.count] {
			sum += a.total(f.val)
		}
		return sum
	}
}

func main() {
	var docArena, parseArena jsonArena
	docArena.nodes = make([]jsonNode, 0, 16384)
	docArena.elems = make([]int32, 0, 8192)
	docArena.fields = make([]jsonField, 0, 6144)
	docArena.strBuf = make([]byte, 0, 32768)

	parseArena.nodes = make([]jsonNode, 0, 16384)
	parseArena.elems = make([]int32, 0, 8192)
	parseArena.fields = make([]jsonField, 0, 6144)
	parseArena.strBuf = make([]byte, 0, 65536)

	written := make([]byte, 0, 131072)

	var sum int64
	var length int
	for n := 20; n > 0; n-- {
		root := docArena.buildDoc(2000)
		written = docArena.writeNode(written[:0], root)
		parseArena.reset()
		p := parser{arena: &parseArena, src: written}
		parsed := p.parseVal()
		sum += parseArena.total(parsed)
		length = len(written)
	}

	fmt.Printf("%d %d\n", sum, length)
}
