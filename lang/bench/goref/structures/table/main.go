package main

import (
	"fmt"
	"os"
)

const (
	gone    int64 = -2
	vacant  int64 = -1
	hashMul int64 = -7046029254386353131
)

type entry struct {
	key int64
	val int64
}

type hashTable struct {
	entries []entry
	mask    int
	live    int
	filled  int
}

func newTable(size int) hashTable {
	entries := make([]entry, size)
	for i := range entries {
		entries[i].key = vacant
	}
	return hashTable{
		entries: entries,
		mask:    size - 1,
	}
}

func (h *hashTable) findSlot(key int64) int {
	entries := h.entries
	mask := h.mask
	i := int((key*hashMul)>>20) & mask
	spare := -1
	for {
		here := entries[i].key
		if here == key {
			return i
		}
		if here == vacant {
			if spare >= 0 {
				return spare
			}
			return i
		}
		if here == gone && spare < 0 {
			spare = i
		}
		i = (i + 1) & mask
	}
}

func (h *hashTable) get(key int64) int64 {
	i := h.findSlot(key)
	if h.entries[i].key == key {
		return h.entries[i].val
	}
	return 0
}

func (h *hashTable) put(key, val int64) {
	i := h.findSlot(key)
	was := h.entries[i].key
	h.entries[i] = entry{key: key, val: val}
	if was != key {
		h.live++
	}
	if was == vacant {
		h.filled++
	}
	if len(h.entries)*3 < h.filled*4 {
		h.grow()
	}
}

func (h *hashTable) remove(key int64) {
	i := h.findSlot(key)
	if h.entries[i].key == key {
		h.entries[i].key = gone
		h.live--
	}
}

func (h *hashTable) grow() {
	size := len(h.entries)
	bigger := size * 2
	if h.live*2 < size {
		bigger = size
	}
	old := h.entries
	next := make([]entry, bigger)
	for i := range next {
		next[i].key = vacant
	}
	mask := bigger - 1
	live := 0
	for _, e := range old {
		if e.key >= 0 {
			idx := int((e.key*hashMul)>>20) & mask
			for next[idx].key != vacant {
				idx = (idx + 1) & mask
			}
			next[idx] = e
			live++
		}
	}
	h.entries = next
	h.mask = mask
	h.live = live
	h.filled = live
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % 1000000007
}

func main() {
	h := newTable(16)
	seed := int64(61)
	for i := int64(0); i < 300000; i++ {
		seed = nextSeed(seed)
		key := (seed >> 8) % 30000
		if (seed>>3)%3 == 0 {
			h.remove(key)
		} else {
			h.put(key, i)
		}
	}

	var hash int64
	for k := int64(0); k < 30000; k++ {
		hash = mix(hash, h.get(k))
	}

	out := fmt.Appendf(make([]byte, 0, 64), "%d %d\n", h.live, hash)
	_, _ = os.Stdout.Write(out)
}
