package main

import "fmt"

const (
	lcgMul  = 1103515245
	lcgAdd  = 12345
	lcgMod  = 1<<31 - 1
	mixMod  = 1000000007
	treeN   = 65536
	treeCap = treeN * 2
)

func nextSeed(seed int64) int64 {
	return (seed*lcgMul + lcgAdd) & lcgMod
}

func pick(seed int64, r int) int {
	return int((seed >> 8) % int64(r))
}

func mix(h, v int64) int64 {
	return (h*131 + v) % mixMod
}

type segNode struct {
	sum  int64
	top  int64
	lazy int64
}

type segTree struct {
	nodes [treeCap]segNode
}

func (s *segTree) give(node int, length int64, d int64) {
	nd := &s.nodes[node]
	nd.sum += d * length
	nd.top += d
	nd.lazy += d
}

func (s *segTree) push(node int, length int64) {
	d := s.nodes[node].lazy
	if d == 0 {
		return
	}
	half := length >> 1
	s.give(node<<1, half, d)
	s.give((node<<1)|1, half, d)
	s.nodes[node].lazy = 0
}

func (s *segTree) update(node, low, high, from, to int, d int64) {
	if to <= low || high <= from {
		return
	}
	length := int64(high - low)
	if from <= low && high <= to {
		s.give(node, length, d)
		return
	}
	s.push(node, length)
	mid := (low + high) >> 1
	l := node << 1
	r := l | 1
	s.update(l, low, mid, from, to, d)
	s.update(r, mid, high, from, to, d)
	s.nodes[node].sum = s.nodes[l].sum + s.nodes[r].sum
	top := s.nodes[l].top
	if s.nodes[r].top > top {
		top = s.nodes[r].top
	}
	s.nodes[node].top = top
}

func (s *segTree) query(node, low, high, from, to int) (int64, int64) {
	if to <= low || high <= from {
		return 0, 0
	}
	if from <= low && high <= to {
		nd := s.nodes[node]
		return nd.sum, nd.top
	}
	s.push(node, int64(high-low))
	mid := (low + high) >> 1
	ls, lt := s.query(node<<1, low, mid, from, to)
	rs, rt := s.query((node<<1)|1, mid, high, from, to)
	if rt > lt {
		lt = rt
	}
	return ls + rs, lt
}

func main() {
	var st segTree
	var seed int64 = 39
	var seen int64
	for i := 0; i < 20000; i++ {
		a := nextSeed(seed)
		b := nextSeed(a)
		x := pick(a, treeN)
		y := pick(b, treeN)
		from, to := x, y
		if y < x {
			from, to = y, x
		}
		to++
		if (a>>3)%2 == 0 {
			st.update(1, 0, treeN, from, to, int64(pick(a, 100)))
		} else {
			total, best := st.query(1, 0, treeN, from, to)
			seen = mix(mix(seen, total%mixMod), best)
		}
		seed = b
	}
	fmt.Println(seen)
}
