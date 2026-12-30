package main

import "fmt"

const (
	lcgMul   = 1103515245
	lcgAdd   = 12345
	lcgMask  = 2147483647
	mixMul   = 131
	mixMod   = 1000000007
	maxNames = 5000
	nowhere  = -1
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

type heapEntry struct {
	prio int32
	name int32
}

func lessEntry(a, b heapEntry) bool {
	return a.prio < b.prio || (a.prio == b.prio && a.name < b.name)
}

type IndexedHeap struct {
	heap  []heapEntry
	place [maxNames]int32
}

func newIndexedHeap() IndexedHeap {
	var h IndexedHeap
	for i := range h.place {
		h.place[i] = nowhere
	}
	return h
}

func (h *IndexedHeap) siftUp(i int) {
	a := h.heap
	item := a[i]
	for i > 0 {
		p := (i - 1) >> 1
		pv := a[p]
		if !lessEntry(item, pv) {
			break
		}
		a[i] = pv
		h.place[pv.name] = int32(i)
		i = p
	}
	a[i] = item
	h.place[item.name] = int32(i)
}

func (h *IndexedHeap) siftDown(i int) {
	a := h.heap
	n := len(a)
	item := a[i]
	for {
		left := i*2 + 1
		if left >= n {
			break
		}
		c := left
		cv := a[left]
		if right := left + 1; right < n && lessEntry(a[right], cv) {
			c = right
			cv = a[right]
		}
		if !lessEntry(cv, item) {
			break
		}
		a[i] = cv
		h.place[cv.name] = int32(i)
		i = c
	}
	a[i] = item
	h.place[item.name] = int32(i)
}

func (h *IndexedHeap) Set(name, prio int32) {
	at := h.place[name]
	if at == nowhere {
		idx := len(h.heap)
		h.heap = append(h.heap, heapEntry{prio: prio, name: name})
		h.place[name] = int32(idx)
		h.siftUp(idx)
		return
	}
	old := h.heap[at].prio
	h.heap[at].prio = prio
	if prio < old {
		h.siftUp(int(at))
	} else if prio > old {
		h.siftDown(int(at))
	}
}

func (h *IndexedHeap) Pop() heapEntry {
	top := h.heap[0]
	n := len(h.heap) - 1
	last := h.heap[n]
	h.heap = h.heap[:n]
	h.place[top.name] = nowhere
	if n > 0 {
		h.heap[0] = last
		h.place[last.name] = 0
		h.siftDown(0)
	}
	return top
}

func main() {
	h := newIndexedHeap()
	var seed int64 = 10
	var seen int64
	for i := 0; i < 200000; i++ {
		seed = nextSeed(seed)
		if (seed>>3)%4 == 0 && len(h.heap) > 0 {
			top := h.Pop()
			seen = mix(mix(seen, int64(top.name)), int64(top.prio))
		} else {
			h.Set(int32(pick(seed, maxNames)), int32((seed>>5)%100000))
		}
	}
	fmt.Printf("%d %d\n", len(h.heap), seen)
}
