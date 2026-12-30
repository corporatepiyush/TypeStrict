package main

import "fmt"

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

type MinHeap []int32

func (h *MinHeap) Push(x int32) {
	a := append(*h, x)
	i := len(a) - 1
	for i > 0 {
		p := (i - 1) >> 1
		pv := a[p]
		if pv <= x {
			break
		}
		a[i] = pv
		i = p
	}
	a[i] = x
	*h = a
}

func (h *MinHeap) Pop() int32 {
	a := *h
	top := a[0]
	n := len(a) - 1
	last := a[n]
	a = a[:n]
	if n > 0 {
		i := 0
		for {
			left := i*2 + 1
			if left >= n {
				break
			}
			c := left
			cv := a[left]
			if right := left + 1; right < n && a[right] < cv {
				c = right
				cv = a[right]
			}
			if last <= cv {
				break
			}
			a[i] = cv
			i = c
		}
		a[i] = last
	}
	*h = a
	return top
}

func main() {
	var h MinHeap
	var seed int64 = 6
	var seen int64
	for i := 0; i < 300000; i++ {
		seed = nextSeed(seed)
		if (seed>>3)%3 == 0 && len(h) > 0 {
			top := h.Pop()
			seen = mix(seen, int64(top))
		} else {
			h.Push(int32(pick(seed, 1000000)))
		}
	}
	fmt.Printf("%d %d %d\n", len(h), h[0], seen)
}
