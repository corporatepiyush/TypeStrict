// Decoder for the binary syntax tree returned by getSourceFile (protocol version 10).
package main

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
)

const (
	nodeLen  = 28
	nodeList = 0xFFFFFFFF
)

// Node kinds, as numbered by `typescript/ast` 7.1.2.
const (
	kindNumericLiteral          = 8
	kindStringLiteral           = 10
	kindIdentifier              = 79
	kindArrowFunction           = 220
	kindParenthesizedExpression = 218
	kindCallExpression          = 214
	kindObjectLiteralExpression = 211
	kindPropertyAccess          = 212
	kindBinaryExpression        = 227
	kindConditionalExpression   = 228
	kindVariableStatement       = 244
	kindExpressionStatement     = 245
	kindVariableDeclaration     = 261
	kindTypeAlias               = 266
	kindPlus                    = 39
	kindAsterisk                = 41
	kindEquals3                 = 36
	kindParameter               = 170
	kindTypeReference           = 184
)

type node struct {
	kind, pos int
	text      string
	kids      []*node
}

func (n *node) find(kind int) *node {
	if n.kind == kind {
		return n
	}
	for _, k := range n.kids {
		if f := k.find(kind); f != nil {
			return f
		}
	}
	return nil
}

func decode(reply json.RawMessage) *node {
	var r struct{ Data string }
	check(json.Unmarshal(reply, &r))
	b, err := base64.StdEncoding.DecodeString(r.Data)
	check(err)
	u32 := func(at int) int { return int(binary.LittleEndian.Uint32(b[at:])) }
	strOffsets, strTable, extended, nodes := u32(24), u32(28), u32(32), u32(40)
	count := (len(b) - nodes) / nodeLen
	field := func(i, off int) int { return u32(nodes + i*nodeLen + off) }
	str := func(i int) string { return string(b[strTable+u32(strOffsets+i*4) : strTable+u32(strOffsets+(i+1)*4)]) }

	var build func(i int) *node
	var children func(i int) []*node
	children = func(i int) (out []*node) {
		c := i + 1
		if c >= count || field(c, 16) != i {
			return nil
		}
		for ; c != 0; c = field(c, 12) {
			if field(c, 0) == nodeList {
				out = append(out, children(c)...) // flatten lists
			} else {
				out = append(out, build(c))
			}
		}
		return out
	}
	build = func(i int) *node {
		n := &node{kind: field(i, 0), pos: field(i, 4)}
		data := field(i, 20)
		switch {
		case n.kind == kindIdentifier:
			n.text = str(data & 0x00FFFFFF)
		case n.kind == kindStringLiteral || n.kind == kindNumericLiteral:
			n.text = str(u32(extended + data&0x00FFFFFF))
		}
		n.kids = children(i)
		return n
	}
	return build(1)
}
