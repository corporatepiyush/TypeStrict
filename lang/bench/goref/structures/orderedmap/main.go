package main

import "fmt"

const (
	lcgMul = 1103515245
	lcgAdd = 12345
	lcgMod = 1<<31 - 1
	mixMod = 1000000007
)

func nextSeed(seed int64) int64 {
	return (seed*lcgMul + lcgAdd) & lcgMod
}

func pick(seed int64, r int) int {
	return int((seed >> 8) % int64(r))
}

func mix(h, v int64) int64 {
	return (h*131 + v) % mixMod
}

type orderEntry struct {
	key   int
	value int
	prev  int32
	next  int32
}

// orderedMap preserves the order in which active keys first arrived using
// a hash index over an array-backed circular doubly linked list.
type orderedMap struct {
	index   map[int]int32
	entries []orderEntry
	free    []int32
}

func newOrderedMap(capHint int) *orderedMap {
	entries := make([]orderEntry, 1, capHint+1)
	// Slot 0 is the circular list sentinel (head = entries[0].next, tail = entries[0].prev).
	return &orderedMap{
		index:   make(map[int]int32, capHint),
		entries: entries,
	}
}

func (m *orderedMap) put(key, value int) {
	if idx, ok := m.index[key]; ok {
		m.entries[idx].value = value
		return
	}
	var idx int32
	if n := len(m.free); n > 0 {
		idx = m.free[n-1]
		m.free = m.free[:n-1]
	} else {
		idx = int32(len(m.entries))
		m.entries = append(m.entries, orderEntry{})
	}
	tail := m.entries[0].prev
	m.entries[idx] = orderEntry{
		key:   key,
		value: value,
		prev:  tail,
		next:  0,
	}
	m.entries[tail].next = idx
	m.entries[0].prev = idx
	m.index[key] = idx
}

func (m *orderedMap) remove(key int) {
	idx, ok := m.index[key]
	if !ok {
		return
	}
	delete(m.index, key)
	e := m.entries[idx]
	m.entries[e.prev].next = e.next
	m.entries[e.next].prev = e.prev
	m.free = append(m.free, idx)
}

func main() {
	m := newOrderedMap(3000)
	var seed int64 = 81
	for i := 0; i < 80000; i++ {
		seed = nextSeed(seed)
		key := pick(seed, 3000)
		if (seed>>3)%4 == 0 {
			m.remove(key)
		} else {
			m.put(key, i)
		}
	}

	var inOrder int64
	for idx := m.entries[0].next; idx != 0; idx = m.entries[idx].next {
		e := m.entries[idx]
		inOrder = mix(mix(inOrder, int64(e.key)), int64(e.value))
	}
	fmt.Printf("%d %d\n", len(m.index), inOrder)
}
