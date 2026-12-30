package main

import (
	"fmt"
	"math/bits"
)

const (
	lcgMul  = 1103515245
	lcgAdd  = 12345
	lcgMask = 2147483647
	mixMul  = 131
	mixMod  = 1000000007
)

func nextSeed(s int64) int64 {
	return (s*lcgMul + lcgAdd) & lcgMask
}

func pick(s, r int64) int64 {
	return (s >> 8) % r
}

func mix(h, v int64) int64 {
	return (h*mixMul + v) % mixMod
}

type MinMaxHeap []int32

func onMin(i int) bool {
	return bits.Len(uint(i+1))&1 == 1
}

func climbMin(h []int32, i int) {
	for i >= 3 {
		g := (i - 3) >> 2
		if h[i] >= h[g] {
			return
		}
		h[i], h[g] = h[g], h[i]
		i = g
	}
}

func climbMax(h []int32, i int) {
	for i >= 3 {
		g := (i - 3) >> 2
		if h[i] <= h[g] {
			return
		}
		h[i], h[g] = h[g], h[i]
		i = g
	}
}

func trickleMin(h []int32, i int) {
	n := len(h)
	for {
		first := i*2 + 1
		if first >= n {
			return
		}
		m := first
		if first+1 < n && h[first+1] < h[m] {
			m = first + 1
		}
		grand := i*4 + 3
		end := grand + 4
		if end > n {
			end = n
		}
		for c := grand; c < end; c++ {
			if h[c] < h[m] {
				m = c
			}
		}
		if h[m] >= h[i] {
			return
		}
		h[i], h[m] = h[m], h[i]
		if m < grand {
			return
		}
		p := (m - 1) >> 1
		if h[m] > h[p] {
			h[m], h[p] = h[p], h[m]
		}
		i = m
	}
}

func trickleMax(h []int32, i int) {
	n := len(h)
	for {
		first := i*2 + 1
		if first >= n {
			return
		}
		m := first
		if first+1 < n && h[first+1] > h[m] {
			m = first + 1
		}
		grand := i*4 + 3
		end := grand + 4
		if end > n {
			end = n
		}
		for c := grand; c < end; c++ {
			if h[c] > h[m] {
				m = c
			}
		}
		if h[m] <= h[i] {
			return
		}
		h[i], h[m] = h[m], h[i]
		if m < grand {
			return
		}
		p := (m - 1) >> 1
		if h[m] < h[p] {
			h[m], h[p] = h[p], h[m]
		}
		i = m
	}
}

func (h *MinMaxHeap) Push(x int32) {
	a := append(*h, x)
	i := len(a) - 1
	if i > 0 {
		p := (i - 1) >> 1
		if onMin(i) {
			if a[i] > a[p] {
				a[i], a[p] = a[p], a[i]
				climbMax(a, p)
			} else {
				climbMin(a, i)
			}
		} else {
			if a[i] < a[p] {
				a[i], a[p] = a[p], a[i]
				climbMin(a, p)
			} else {
				climbMax(a, i)
			}
		}
	}
	*h = a
}

func (h MinMaxHeap) MaxIndex() int {
	n := len(h)
	if n <= 1 {
		return 0
	}
	if n == 2 || h[2] <= h[1] {
		return 1
	}
	return 2
}

func (h *MinMaxHeap) RemoveAt(i int) int32 {
	a := *h
	val := a[i]
	n := len(a) - 1
	last := a[n]
	a = a[:n]
	if i < n {
		a[i] = last
		if onMin(i) {
			trickleMin(a, i)
		} else {
			trickleMax(a, i)
		}
	}
	*h = a
	return val
}

func main() {
	var h MinMaxHeap
	var seed int64 = 8
	var seen int64
	for i := 0; i < 200000; i++ {
		seed = nextSeed(seed)
		what := (seed >> 3) % 4
		if what <= 1 && len(h) > 0 {
			at := 0
			if what != 0 {
				at = h.MaxIndex()
			}
			taken := h.RemoveAt(at)
			seen = mix(seen, int64(taken))
		} else {
			h.Push(int32(pick(seed, 1000000)))
		}
	}
	fmt.Printf("%d %d %d %d\n", len(h), h[0], h[h.MaxIndex()], seen)
}
