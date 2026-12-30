package main

import (
	"fmt"
	"os"
)

const (
	numNodes = 100000
	numEdges = 150000
)

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

// radixSort48 sorts 48-bit unsigned integers in 4 passes of 12 bits.
func radixSort48(a []uint64) {
	tmp := make([]uint64, len(a))
	var cnt [4096]int
	src, dst := a, tmp
	for shift := uint(0); shift < 48; shift += 12 {
		clear(cnt[:])
		for _, v := range src {
			cnt[(v>>shift)&0xfff]++
		}
		sum := 0
		for i := range cnt {
			c := cnt[i]
			cnt[i] = sum
			sum += c
		}
		for _, v := range src {
			b := (v >> shift) & 0xfff
			dst[cnt[b]] = v
			cnt[b]++
		}
		src, dst = dst, src
	}
}

func main() {
	edges := make([]uint64, numEdges)
	seed := int64(29)
	for i := 0; i < numEdges; i++ {
		a := nextSeed(seed)
		b := nextSeed(a)
		c := nextSeed(b)
		w := uint64((a >> 8) % 10000)
		u := uint64((b >> 8) % numNodes)
		v := uint64((c >> 8) % numNodes)
		edges[i] = (w << 34) | (u << 17) | v
		seed = c
	}

	radixSort48(edges)

	parent := make([]int32, numNodes)
	size := make([]int32, numNodes)
	for i := int32(0); i < numNodes; i++ {
		parent[i] = i
		size[i] = 1
	}

	var weight int64
	used := 0
	sets := numNodes

	for _, e := range edges {
		x := int32((e >> 17) & 0x1ffff)
		for parent[x] != x {
			p := parent[x]
			g := parent[p]
			parent[x] = g
			x = g
		}
		y := int32(e & 0x1ffff)
		for parent[y] != y {
			p := parent[y]
			g := parent[p]
			parent[y] = g
			y = g
		}
		if x != y {
			if size[x] < size[y] {
				x, y = y, x
			}
			parent[y] = x
			size[x] += size[y]
			sets--
			weight += int64(e >> 34)
			used++
		}
	}

	out := fmt.Appendf(make([]byte, 0, 64), "%d %d %d\n", weight, used, sets)
	_, _ = os.Stdout.Write(out)
}
