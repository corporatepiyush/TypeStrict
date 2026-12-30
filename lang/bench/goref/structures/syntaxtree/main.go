package main

import (
	"fmt"
	"os"
	"strconv"
)

type nodeKind uint8

const (
	kindNum nodeKind = iota
	kindNeg
	kindBin
)

const (
	opPlus  byte = '+'
	opMinus byte = '-'
	opTimes byte = '*'
	modulus      = 1000003
)

type node struct {
	val  int64
	l, r int32
	kind nodeKind
}

type parser struct {
	src   []byte
	pos   int
	nodes []node
}

func (p *parser) add(n node) int32 {
	id := int32(len(p.nodes))
	p.nodes = append(p.nodes, n)
	return id
}

func (p *parser) parseAtom() int32 {
	if p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '(' {
			p.pos++
			e := p.parseSum()
			p.pos++ // skip ')'
			return e
		}
		if c == opMinus {
			p.pos++
			x := p.parseAtom()
			return p.add(node{kind: kindNeg, l: x})
		}
	}
	var v int64
	src := p.src
	i := p.pos
	for i < len(src) {
		c := src[i]
		if c < '0' || c > '9' {
			break
		}
		v = v*10 + int64(c-'0')
		i++
	}
	p.pos = i
	return p.add(node{kind: kindNum, val: v})
}

func (p *parser) parseProduct() int32 {
	left := p.parseAtom()
	for p.pos < len(p.src) && p.src[p.pos] == opTimes {
		p.pos++
		right := p.parseAtom()
		left = p.add(node{kind: kindBin, val: int64(opTimes), l: left, r: right})
	}
	return left
}

func (p *parser) parseSum() int32 {
	left := p.parseProduct()
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c != opPlus && c != opMinus {
			break
		}
		p.pos++
		right := p.parseProduct()
		left = p.add(node{kind: kindBin, val: int64(c), l: left, r: right})
	}
	return left
}

func evalTree(nodes []node, id int32) int64 {
	n := nodes[id]
	switch n.kind {
	case kindNum:
		return n.val
	case kindNeg:
		return -evalTree(nodes, n.l)
	default:
		a := evalTree(nodes, n.l)
		b := evalTree(nodes, n.r)
		switch byte(n.val) {
		case opPlus:
			return (a + b) % modulus
		case opMinus:
			return (a - b) % modulus
		default:
			return (a * b) % modulus
		}
	}
}

func depthTree(nodes []node, id int32) int {
	n := nodes[id]
	switch n.kind {
	case kindNum:
		return 1
	case kindNeg:
		return depthTree(nodes, n.l) + 1
	default:
		dl := depthTree(nodes, n.l)
		dr := depthTree(nodes, n.r)
		if dr > dl {
			return dr + 1
		}
		return dl + 1
	}
}

func writeTree(dst []byte, nodes []node, id int32) []byte {
	n := nodes[id]
	switch n.kind {
	case kindNum:
		return strconv.AppendInt(dst, n.val, 10)
	case kindNeg:
		dst = append(dst, '-')
		return writeTree(dst, nodes, n.l)
	default:
		dst = append(dst, '(')
		dst = writeTree(dst, nodes, n.l)
		dst = append(dst, byte(n.val))
		dst = writeTree(dst, nodes, n.r)
		return append(dst, ')')
	}
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % 1000000007
}

func genExpr(dst []byte, seed int64, depth int) ([]byte, int64) {
	a := nextSeed(seed)
	what := (a >> 8) % 5
	if depth >= 6 || what == 0 {
		return strconv.AppendInt(dst, (a>>8)%997, 10), a
	}
	if what == 1 {
		dst = append(dst, '-', '(')
		dst, a = genExpr(dst, a, depth+1)
		return append(dst, ')'), a
	}
	if what == 4 {
		dst, a = genExpr(dst, a, depth+1)
		dst = append(dst, '*')
		return genExpr(dst, a, depth+1)
	}
	op := opPlus
	if what == 3 {
		op = opMinus
	}
	dst = append(dst, '(')
	dst, a = genExpr(dst, a, depth+1)
	dst = append(dst, op)
	dst, a = genExpr(dst, a, depth+1)
	return append(dst, ')'), a
}

func main() {
	exprBuf := make([]byte, 0, 512)
	writeBuf := make([]byte, 0, 512)
	p := parser{nodes: make([]node, 0, 256)}

	seed := int64(17)
	var hash int64
	for i := 0; i < 5000; i++ {
		exprBuf, seed = genExpr(exprBuf[:0], seed, 0)

		p.src = exprBuf
		p.pos = 0
		p.nodes = p.nodes[:0]
		root1 := p.parseSum()
		v1 := evalTree(p.nodes, root1)
		d1 := depthTree(p.nodes, root1)

		writeBuf = writeTree(writeBuf[:0], p.nodes, root1)

		p.src = writeBuf
		p.pos = 0
		p.nodes = p.nodes[:0]
		root2 := p.parseSum()
		v2 := evalTree(p.nodes, root2)

		var dFlag int64
		if d1 > 0 {
			dFlag = 1
		}
		hash = mix(mix(mix(hash, v1+modulus), v2+modulus), dFlag)
	}

	out := fmt.Appendf(make([]byte, 0, 32), "%d\n", hash)
	_, _ = os.Stdout.Write(out)
}
