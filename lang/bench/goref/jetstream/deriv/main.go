package main

import "fmt"

const (
	kindConst uint8 = iota
	kindVar
	kindAdd
	kindMul
)

const (
	nodeZero int32 = 0
	nodeOne  int32 = 1
	nodeX    int32 = 2
)

type node struct {
	l, r int32 // for kindConst: low/high 32 bits of int64 value
	kind uint8
}

func (n node) constVal() int64 {
	return int64(uint32(n.l)) | int64(n.r)<<32
}

type arena struct {
	nodes []node
}

func (a *arena) reset() {
	a.nodes = a.nodes[:3]
}

func (a *arena) c(v int64) int32 {
	if v == 0 {
		return nodeZero
	}
	if v == 1 {
		return nodeOne
	}
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, node{l: int32(v), r: int32(v >> 32), kind: kindConst})
	return id
}

func (a *arena) add(l, r int32) int32 {
	if l == nodeZero {
		return r
	}
	if r == nodeZero {
		return l
	}
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, node{l: l, r: r, kind: kindAdd})
	return id
}

func (a *arena) mul(l, r int32) int32 {
	if l == nodeZero || r == nodeZero {
		return nodeZero
	}
	if l == nodeOne {
		return r
	}
	if r == nodeOne {
		return l
	}
	id := int32(len(a.nodes))
	a.nodes = append(a.nodes, node{l: l, r: r, kind: kindMul})
	return id
}

func (a *arena) deriv(id int32) int32 {
	n := a.nodes[id]
	switch n.kind {
	case kindConst:
		return nodeZero
	case kindVar:
		return nodeOne
	case kindAdd:
		nl := a.nodes[n.l]
		var dl int32
		switch nl.kind {
		case kindConst:
			dl = nodeZero
		case kindVar:
			dl = nodeOne
		default:
			dl = a.deriv(n.l)
		}
		nr := a.nodes[n.r]
		var dr int32
		switch nr.kind {
		case kindConst:
			dr = nodeZero
		case kindVar:
			dr = nodeOne
		default:
			dr = a.deriv(n.r)
		}
		return a.add(dl, dr)
	default:
		nl := a.nodes[n.l]
		var dl int32
		switch nl.kind {
		case kindConst:
			dl = nodeZero
		case kindVar:
			dl = nodeOne
		default:
			dl = a.deriv(n.l)
		}
		nr := a.nodes[n.r]
		var dr int32
		switch nr.kind {
		case kindConst:
			dr = nodeZero
		case kindVar:
			dr = nodeOne
		default:
			dr = a.deriv(n.r)
		}
		return a.add(a.mul(dl, n.r), a.mul(n.l, dr))
	}
}

func treeSize(nodes []node, id int32) int64 {
	var total int64
	for {
		n := nodes[id]
		if n.kind < kindAdd {
			return total + 1
		}
		total++
		if nodes[n.l].kind < kindAdd {
			total++
		} else {
			total += treeSize(nodes, n.l)
		}
		id = n.r
	}
}

func treeValue(nodes []node, id int32, at int64) int64 {
	n := nodes[id]
	switch n.kind {
	case kindConst:
		return n.constVal()
	case kindVar:
		return at
	case kindAdd:
		var lv, rv int64
		nl := nodes[n.l]
		switch nl.kind {
		case kindConst:
			lv = nl.constVal()
		case kindVar:
			lv = at
		default:
			lv = treeValue(nodes, n.l, at)
		}
		nr := nodes[n.r]
		switch nr.kind {
		case kindConst:
			rv = nr.constVal()
		case kindVar:
			rv = at
		default:
			rv = treeValue(nodes, n.r, at)
		}
		return lv + rv
	default:
		var lv, rv int64
		nl := nodes[n.l]
		switch nl.kind {
		case kindConst:
			lv = nl.constVal()
		case kindVar:
			lv = at
		default:
			lv = treeValue(nodes, n.l, at)
		}
		nr := nodes[n.r]
		switch nr.kind {
		case kindConst:
			rv = nr.constVal()
		case kindVar:
			rv = at
		default:
			rv = treeValue(nodes, n.r, at)
		}
		return lv * rv
	}
}

func (a *arena) power(n int64) int32 {
	if n <= 0 {
		return nodeOne
	}
	return a.mul(a.add(nodeX, a.c(n)), a.power(n-1))
}

func main() {
	var a arena
	a.nodes = make([]node, 3, 16384)
	a.nodes[nodeZero] = node{l: 0, r: 0, kind: kindConst}
	a.nodes[nodeOne] = node{l: 1, r: 0, kind: kindConst}
	a.nodes[nodeX] = node{kind: kindVar}

	var sizes, values int64
	for n := 2000; ; n-- {
		a.reset()
		result := a.deriv(a.deriv(a.deriv(a.power(9))))
		if n <= 0 {
			break
		}
		sizes += treeSize(a.nodes, result)
		values += treeValue(a.nodes, result, 3)
	}

	fmt.Printf("%d %d\n", sizes, values)
}
