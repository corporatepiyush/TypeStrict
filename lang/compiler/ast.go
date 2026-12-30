// Decoder for the binary syntax tree of `tsc --api` (protocol version 10).
package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"slices"
	"sync"
)

const (
	nodeLen  = 28
	nodeList = 0xFFFFFFFF
)

// Node kinds as numbered by `typescript/ast` 7.1.2.
const (
	kEndOfFile    = 1
	kNumber       = 8
	kString       = 10
	kLess         = 29
	kGreater      = 31
	kLessEq       = 32
	kGreaterEq    = 33
	kEquals3      = 36
	kNotEq3       = 37
	kArrow        = 38
	kPlus         = 39
	kMinus        = 40
	kStar         = 41
	kSlash        = 43
	kPercent      = 44
	kNot          = 53
	kAndAnd       = 55
	kOrOr         = 56
	kQuestion     = 57
	kColon        = 58
	kEquals       = 63
	kIdentifier   = 79
	kExport       = 94
	kFalse        = 96
	kTrue         = 111
	kVoidKw       = 115
	kBooleanKw    = 135
	kReadonlyKw   = 147
	kNumberKw     = 149
	kStringKw     = 153
	kPropertySig  = 172
	kParameter    = 170
	kTypeRef      = 184
	kFunctionType = 185
	kTypeLiteral  = 188
	kTupleType    = 190
	kUnionType    = 193
	kLiteralType  = 202
	kObjectLit    = 211
	kArrayLit     = 210 // a tuple: there are no arrays
	kElement      = 213 // one part of a tuple, `t[0]`
	kPropAccess   = 212
	kCall         = 214
	kParen        = 218
	kArrowFn      = 220
	kFunctionExpr = 219 // only `function*`, the body of a do-block
	kYield        = 230 // only `yield`
	kPrefixUnary  = 225
	kBinary       = 227
	kConditional  = 228
	kBinding      = 209
	kObjectBind   = 207
	kArrayBind    = 208 // `[a, b]`, on a tuple
	kOmitted      = 233 // the gap in `[, b]`
	kTemplate     = 229
	kTemplateSpan = 240
	kTemplateHead = 15
	kTemplateMid  = 16
	kTemplateTail = 17
	kPlainText    = 14 // a template with nothing to substitute
	kSpread       = 305
	kBlock        = 242
	kVarStmt      = 244
	kExprStmt     = 245
	kReturn       = 254
	kVarDecl      = 261
	kVarDeclList  = 262
	kTypeAlias    = 266
	kInterface    = 265 // only a kind's declaration
	kPropAssign   = 303
	kShorthand    = 304
	kSourceFile   = 307
	kWhole        = 1000 // ours: a whole number, which the checker read as `__n(number)`
)

// node is one syntax node decoded from the checker, which every later stage walks.
type node struct {
	index, kind, pos, end, flags int
	op                           int // operator of a prefix expression
	text                         string
	kids                         []*node
	parent                       *node
}

// child finds the first direct child of a kind, or nil.
func (n *node) child(kind int) *node {
	for _, k := range n.kids {
		if k.kind == kind {
			return k
		}
	}
	return nil
}

// tree is a file's syntax tree and the handle the checker knows it by.
type tree struct {
	root *node
	file string // the handle part that names this file
}

// prefixOperators are the checker's codes for the two prefix operators the language has.
var prefixOperators = [8]int{1: kMinus, 3: kNot}

// binaries are the buffers syntax trees are unpacked in, one after another.
var binaries = sync.Pool{New: func() any { return new([]byte) }}

// decode unpacks the checker's binary syntax tree, far cheaper than one request per node.
func decode(data []byte) tree {
	// the bytes are dead once the nodes are built: names are copied out of them
	buffer := binaries.Get().(*[]byte)
	defer binaries.Put(buffer)
	need := base64.StdEncoding.DecodedLen(len(data))
	*buffer = slices.Grow((*buffer)[:0], need)
	b := (*buffer)[:need]
	length, err := base64.StdEncoding.Decode(b, data)
	check(err)
	b = b[:length]
	u32 := func(at int) int { return int(binary.LittleEndian.Uint32(b[at:])) }
	strOffsets, strTable, extended, nodes := u32(24), u32(28), u32(32), u32(40)
	count := (len(b) - nodes) / nodeLen
	field := func(i, off int) int { return u32(nodes + i*nodeLen + off) }
	// One copy of all the names, which each node takes a slice of; one block for all the
	// nodes and one for all the lists of children, so that a walk reads memory in order.
	end := 0
	for i := range (strTable - strOffsets) / 4 {
		end = max(end, u32(strOffsets+i*4))
	}
	names := string(b[strTable : strTable+end])
	str := func(i int) string { return names[u32(strOffsets+i*4):u32(strOffsets+(i+1)*4)] }
	slab := make([]node, count)
	links := make([]*node, 0, count)
	var pending []*node

	var build func(i int, parent *node) *node
	var children func(i int, owner *node)
	// children pushes the children of record i onto `pending`, lists flattened.
	children = func(i int, owner *node) {
		c := i + 1
		if c >= count || field(c, 16) != i {
			return
		}
		for ; c != 0; c = field(c, 12) {
			if field(c, 0) == nodeList {
				children(c, owner)
			} else {
				pending = append(pending, build(c, owner))
			}
		}
	}
	build = func(i int, parent *node) *node {
		n := &slab[i]
		*n = node{index: i, kind: field(i, 0), pos: field(i, 4), end: field(i, 8), flags: field(i, 24), parent: parent}
		data := field(i, 20)
		switch n.kind {
		case kIdentifier:
			n.text = str(data & 0x00FFFFFF)
		case kString, kNumber, kPlainText, kTemplateHead, kTemplateMid, kTemplateTail:
			n.text = str(u32(extended + data&0x00FFFFFF))
		case kPrefixUnary:
			n.op = prefixOperators[(data>>24)&7]
		}
		mark := len(pending)
		children(i, n)
		if len(pending) > mark {
			start := len(links)
			links = append(links, pending[mark:]...)
			n.kids = links[start:len(links):len(links)]
			pending = pending[:mark]
		}
		return n
	}
	id := binary.LittleEndian.Uint64(b[44:])
	return tree{root: build(1, nil), file: fmt.Sprintf("#%d", id)}
}
