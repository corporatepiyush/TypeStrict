package main

import "fmt"

type entry struct {
	key   int64
	value int64
	next  uint32 // 1-based index into entries, 0 = end of chain
}

type hashTable struct {
	buckets []uint32 // 1-based head index into entries, 0 = empty
	entries []entry
}

func newHashTable(buckets int) hashTable {
	return hashTable{
		buckets: make([]uint32, buckets),
		entries: make([]entry, 0, buckets),
	}
}

func (t *hashTable) grow() {
	newLen := len(t.buckets) * 2
	mask := uint64(newLen - 1)
	nb := make([]uint32, newLen)
	entries := t.entries
	for i := range entries {
		slot := (uint64(entries[i].key) * 2654435761 >> 8) & mask
		entries[i].next = nb[slot]
		nb[slot] = uint32(i + 1)
	}
	t.buckets = nb
}

func (t *hashTable) put(key, value int64) {
	buckets := t.buckets
	slot := (uint64(key) * 2654435761 >> 8) & uint64(len(buckets)-1)
	entries := t.entries
	for idx := buckets[slot]; idx != 0; idx = entries[idx-1].next {
		if entries[idx-1].key == key {
			entries[idx-1].value = value
			return
		}
	}
	t.entries = append(entries, entry{
		key:   key,
		value: value,
		next:  buckets[slot],
	})
	buckets[slot] = uint32(len(t.entries))
	if len(buckets) < len(t.entries) {
		t.grow()
	}
}

func (t *hashTable) lookup(key int64) int64 {
	buckets := t.buckets
	slot := (uint64(key) * 2654435761 >> 8) & uint64(len(buckets)-1)
	entries := t.entries
	for idx := buckets[slot]; idx != 0; idx = entries[idx-1].next {
		if entries[idx-1].key == key {
			return entries[idx-1].value
		}
	}
	return 0
}

func main() {
	t := newHashTable(16)
	for i := int64(0); i < 200000; i++ {
		t.put((i*7)%100003, i)
	}

	var found int64
	for i := int64(0); i < 1000000; i++ {
		found += t.lookup(i % 150000)
	}

	var walked int64
	entries := t.entries
	for _, head := range t.buckets {
		for idx := head; idx != 0; idx = entries[idx-1].next {
			walked += entries[idx-1].value
		}
	}

	fmt.Printf("%d %d %d\n", len(t.entries), found, walked)
}
