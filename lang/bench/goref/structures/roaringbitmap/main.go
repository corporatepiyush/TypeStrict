package main

import (
	"fmt"
	"math/bits"
)

const (
	lcgMul     = 1103515245
	lcgAdd     = 12345
	lcgMod     = 1<<31 - 1
	arrayLimit = 4096
)

func nextSeed(seed int64) int64 {
	return (seed*lcgMul + lcgAdd) & lcgMod
}

func pick(seed int64, r int) int {
	return int((seed >> 8) % int64(r))
}

type container struct {
	isBits bool
	count  int
	values []uint16
	words  *[1024]uint64
}

func (c *container) add(v uint16) {
	if c.isBits {
		idx := v >> 6
		mask := uint64(1) << (v & 63)
		if (c.words[idx] & mask) == 0 {
			c.words[idx] |= mask
			c.count++
		}
		return
	}

	vals := c.values
	lo, hi := 0, len(vals)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if vals[mid] < v {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(vals) && vals[lo] == v {
		return
	}

	vals = append(vals, 0)
	copy(vals[lo+1:], vals[lo:])
	vals[lo] = v
	c.values = vals

	if len(vals) > arrayLimit {
		w := new([1024]uint64)
		for _, x := range vals {
			w[x>>6] |= uint64(1) << (x & 63)
		}
		c.words = w
		c.count = len(vals)
		c.values = nil
		c.isBits = true
	}
}

func (c *container) cardinality() int {
	if c.isBits {
		return c.count
	}
	return len(c.values)
}

func andCount(a, b *container) int {
	if a.isBits && b.isBits {
		total := 0
		aw, bw := a.words, b.words
		for i := 0; i < 1024; i++ {
			total += bits.OnesCount64(aw[i] & bw[i])
		}
		return total
	}
	if !a.isBits && b.isBits {
		total := 0
		bw := b.words
		for _, v := range a.values {
			if (bw[v>>6] & (uint64(1) << (v & 63))) != 0 {
				total++
			}
		}
		return total
	}
	if a.isBits && !b.isBits {
		total := 0
		aw := a.words
		for _, v := range b.values {
			if (aw[v>>6] & (uint64(1) << (v & 63))) != 0 {
				total++
			}
		}
		return total
	}

	// Both are sorted array containers: two-pointer merge intersection.
	av, bv := a.values, b.values
	i, j, total := 0, 0, 0
	for i < len(av) && j < len(bv) {
		if av[i] == bv[j] {
			total++
			i++
			j++
		} else if av[i] < bv[j] {
			i++
		} else {
			j++
		}
	}
	return total
}

type roaringBitmap struct {
	blocks map[int]*container
}

func newRoaringBitmap() *roaringBitmap {
	return &roaringBitmap{blocks: make(map[int]*container, 64)}
}

func (r *roaringBitmap) add(x int) {
	high := x >> 16
	low := uint16(x & 65535)
	c, ok := r.blocks[high]
	if !ok {
		c = &container{values: make([]uint16, 0, 16)}
		r.blocks[high] = c
	}
	c.add(low)
}

func build(seed int64, stride int) *roaringBitmap {
	r := newRoaringBitmap()
	for i := 0; i < 40000; i++ {
		seed = nextSeed(seed)
		var x int
		if (seed>>4)%4 < 3 {
			x = (pick(seed, 190000) * stride) % 196608
		} else {
			x = pick(seed, 4000000)
		}
		r.add(x)
	}
	return r
}

func main() {
	a := build(33, 1)
	b := build(35, 3)

	sizeA := 0
	for _, c := range a.blocks {
		sizeA += c.cardinality()
	}
	sizeB := 0
	for _, c := range b.blocks {
		sizeB += c.cardinality()
	}
	shared := 0
	for k, c := range a.blocks {
		if d, ok := b.blocks[k]; ok {
			shared += andCount(c, d)
		}
	}
	fmt.Printf("%d %d %d %d\n", sizeA, sizeB, shared, sizeA+sizeB-shared)
}
