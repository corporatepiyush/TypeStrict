package main

import (
	"fmt"
	"os"
	"slices"
)

const (
	topK     = 100
	streamN  = 2000000
	modValue = 1000000007
)

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % modValue
}

func siftUp(h *[topK]int64, i int) {
	v := h[i]
	for i > 0 {
		p := (i - 1) >> 1
		if h[p] <= v {
			break
		}
		h[i] = h[p]
		i = p
	}
	h[i] = v
}

func siftDown(h *[topK]int64, v int64) {
	i := 0
	for {
		left := i*2 + 1
		if left >= topK {
			break
		}
		small := left
		right := left + 1
		if right < topK && h[right] < h[left] {
			small = right
		}
		if v <= h[small] {
			break
		}
		h[i] = h[small]
		i = small
	}
	h[i] = v
}

func main() {
	var h [topK]int64
	seed := int64(12)

	for i := 0; i < topK; i++ {
		seed = nextSeed(seed)
		x := (seed >> 3) % modValue
		h[i] = x
		siftUp(&h, i)
	}
	for i := topK; i < streamN; i++ {
		seed = nextSeed(seed)
		x := (seed >> 3) % modValue
		if h[0] < x {
			siftDown(&h, x)
		}
	}

	slices.Sort(h[:])
	var hash int64
	for _, x := range h {
		hash = mix(hash, x)
	}

	out := fmt.Appendf(make([]byte, 0, 64), "%d %d %d\n", topK, h[0], hash)
	_, _ = os.Stdout.Write(out)
}
