package main

import (
	"fmt"
	"os"
)

type xaInternal struct {
	slots [64]int32
	used  int32
}

type xaLeaf struct {
	vals    [64]int64
	present uint64
}

// xarray is a 5-level 64-way radix tree for sparse indexes below 2^30
// (shifts 24, 18, 12, 6, 0).
type xarray struct {
	internals []xaInternal
	leaves    []xaLeaf
	freeInt   []int32
	freeLeaf  []int32
	root      int32
}

func newXArray() xarray {
	return xarray{
		internals: make([]xaInternal, 1, 4096), // index 0 is empty sentinel
		leaves:    make([]xaLeaf, 1, 8192),     // index 0 is empty sentinel
		freeInt:   make([]int32, 0, 256),
		freeLeaf:  make([]int32, 0, 512),
	}
}

func (x *xarray) allocInternal() int32 {
	if n := len(x.freeInt); n > 0 {
		id := x.freeInt[n-1]
		x.freeInt = x.freeInt[:n-1]
		x.internals[id] = xaInternal{}
		return id
	}
	id := int32(len(x.internals))
	x.internals = append(x.internals, xaInternal{})
	return id
}

func (x *xarray) allocLeaf() int32 {
	if n := len(x.freeLeaf); n > 0 {
		id := x.freeLeaf[n-1]
		x.freeLeaf = x.freeLeaf[:n-1]
		x.leaves[id].present = 0
		return id
	}
	id := int32(len(x.leaves))
	x.leaves = append(x.leaves, xaLeaf{})
	return id
}

func (x *xarray) get(index int64) int64 {
	cur := x.root
	if cur == 0 {
		return -1
	}
	internals := x.internals
	cur = internals[cur].slots[(index>>24)&63]
	if cur == 0 {
		return -1
	}
	cur = internals[cur].slots[(index>>18)&63]
	if cur == 0 {
		return -1
	}
	cur = internals[cur].slots[(index>>12)&63]
	if cur == 0 {
		return -1
	}
	leafIdx := internals[cur].slots[(index>>6)&63]
	if leafIdx == 0 {
		return -1
	}
	slot := uint(index & 63)
	leaf := &x.leaves[leafIdx]
	if leaf.present&(uint64(1)<<slot) == 0 {
		return -1
	}
	return leaf.vals[slot]
}

func (x *xarray) set(index, v int64) {
	if x.root == 0 {
		x.root = x.allocInternal()
	}
	p0 := x.root
	s0 := (index >> 24) & 63
	p1 := x.internals[p0].slots[s0]
	if p1 == 0 {
		p1 = x.allocInternal()
		x.internals[p0].slots[s0] = p1
		x.internals[p0].used++
	}

	s1 := (index >> 18) & 63
	p2 := x.internals[p1].slots[s1]
	if p2 == 0 {
		p2 = x.allocInternal()
		x.internals[p1].slots[s1] = p2
		x.internals[p1].used++
	}

	s2 := (index >> 12) & 63
	p3 := x.internals[p2].slots[s2]
	if p3 == 0 {
		p3 = x.allocInternal()
		x.internals[p2].slots[s2] = p3
		x.internals[p2].used++
	}

	s3 := (index >> 6) & 63
	leafIdx := x.internals[p3].slots[s3]
	if leafIdx == 0 {
		leafIdx = x.allocLeaf()
		x.internals[p3].slots[s3] = leafIdx
		x.internals[p3].used++
	}

	s4 := uint(index & 63)
	leaf := &x.leaves[leafIdx]
	leaf.present |= uint64(1) << s4
	leaf.vals[s4] = v
}

func (x *xarray) erase(index int64) {
	p0 := x.root
	if p0 == 0 {
		return
	}
	s0 := (index >> 24) & 63
	p1 := x.internals[p0].slots[s0]
	if p1 == 0 {
		return
	}
	s1 := (index >> 18) & 63
	p2 := x.internals[p1].slots[s1]
	if p2 == 0 {
		return
	}
	s2 := (index >> 12) & 63
	p3 := x.internals[p2].slots[s2]
	if p3 == 0 {
		return
	}
	s3 := (index >> 6) & 63
	leafIdx := x.internals[p3].slots[s3]
	if leafIdx == 0 {
		return
	}

	s4 := uint(index & 63)
	bit := uint64(1) << s4
	leaf := &x.leaves[leafIdx]
	if leaf.present&bit == 0 {
		return
	}
	leaf.present &^= bit
	if leaf.present != 0 {
		return
	}

	x.freeLeaf = append(x.freeLeaf, leafIdx)
	x.internals[p3].slots[s3] = 0
	x.internals[p3].used--
	if x.internals[p3].used != 0 {
		return
	}

	x.freeInt = append(x.freeInt, p3)
	x.internals[p2].slots[s2] = 0
	x.internals[p2].used--
	if x.internals[p2].used != 0 {
		return
	}

	x.freeInt = append(x.freeInt, p2)
	x.internals[p1].slots[s1] = 0
	x.internals[p1].used--
	if x.internals[p1].used != 0 {
		return
	}

	x.freeInt = append(x.freeInt, p1)
	x.internals[p0].slots[s0] = 0
	x.internals[p0].used--
	if x.internals[p0].used == 0 {
		x.freeInt = append(x.freeInt, p0)
		x.root = 0
	}
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % 1000000007
}

func main() {
	a := newXArray()
	seed := int64(51)
	for i := int64(0); i < 60000; i++ {
		seed = nextSeed(seed)
		clustered := (seed >> 8) % 50000
		index := clustered
		if (seed>>4)%3 == 0 {
			index = clustered * 20011
		}
		if (seed>>3)%4 == 0 {
			a.erase(index)
		} else {
			a.set(index, i)
		}
	}

	var near, far int64
	for i := int64(0); i < 50000; i++ {
		near = mix(near, a.get(i)+1)
	}
	for i := int64(0); i < 50000; i++ {
		far = mix(far, a.get(i*20011)+1)
	}

	out := fmt.Appendf(make([]byte, 0, 64), "%d %d\n", near, far)
	_, _ = os.Stdout.Write(out)
}
