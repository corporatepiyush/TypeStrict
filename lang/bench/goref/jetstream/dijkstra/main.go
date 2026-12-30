package main

import "fmt"

const (
	numNodes = 20000
	numEdges = 120000
	deg      = numEdges / numNodes
	far      = 1000000000
)

type edge struct {
	to     int32
	weight int32
}

type minHeap []uint64

func (hp *minHeap) push(val uint64) {
	h := append(*hp, val)
	i := uint(len(h) - 1)
	for i > 0 {
		p := (i - 1) >> 1
		if h[p] <= val {
			break
		}
		h[i] = h[p]
		i = p
	}
	h[i] = val
	*hp = h
}

func (hp *minHeap) pop() uint64 {
	h := *hp
	top := h[0]
	n := uint(len(h) - 1)
	last := h[n]
	h = h[:n]
	if n > 0 {
		i := uint(0)
		for {
			l := i*2 + 1
			if l >= n {
				break
			}
			m := l
			if r := l + 1; r < n && h[r] < h[l] {
				m = r
			}
			if last <= h[m] {
				break
			}
			h[i] = h[m]
			i = m
		}
		h[i] = last
	}
	*hp = h
	return top
}

func main() {
	var adj [numNodes][deg]edge
	var count [numNodes]uint8

	var seed uint64 = 7
	for i := 0; i < numEdges; i++ {
		from := i % numNodes
		a := (seed*1103515245 + 12345) & 0x7fffffff
		b := (a*1103515245 + 12345) & 0x7fffffff
		seed = b
		idx := count[from]
		adj[from][idx] = edge{
			to:     int32((a >> 8) % numNodes),
			weight: int32((b>>8)%1000 + 1),
		}
		count[from] = idx + 1
	}

	var best [numNodes]int32
	for i := range best {
		best[i] = far
	}
	best[0] = 0

	h := make(minHeap, 0, numNodes*2)
	h.push(0)

	for len(h) > 0 {
		entry := h.pop()
		d := int32(entry >> 16)
		u := uint32(entry & 0xffff)
		if d > best[u] {
			continue
		}
		edges := &adj[u]
		n := count[u]
		for i := uint8(0); i < n; i++ {
			e := edges[i]
			nd := d + e.weight
			if nd < best[e.to] {
				best[e.to] = nd
				h.push(uint64(nd)<<16 | uint64(e.to))
			}
		}
	}

	var total int64
	for _, d := range best {
		if d < far {
			total += int64(d)
		}
	}
	fmt.Printf("%d %d\n", total, best[numNodes-1])
}
