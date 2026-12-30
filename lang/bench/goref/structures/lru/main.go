package main

import "fmt"

const (
	lcgMul   = 1103515245
	lcgAdd   = 12345
	lcgMask  = 2147483647
	mixMul   = 131
	mixMod   = 1000000007
	capacity = 1000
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

type lruNode struct {
	key  int64
	val  int64
	prev int32
	next int32
}

// LRUCache uses a fixed-size doubly-linked list arena (node 0 is sentinel)
// plus a hash map for O(1) lookup, touch, and eviction.
// nodes[0].next is the least recently used entry; nodes[0].prev is the most recently used.
type LRUCache struct {
	nodes  [capacity + 1]lruNode
	index  map[int64]int32
	size   int32
	hits   int64
	misses int64
}

func newLRUCache() LRUCache {
	return LRUCache{
		index: make(map[int64]int32, capacity),
	}
}

func (c *LRUCache) unlink(idx int32) {
	p := c.nodes[idx].prev
	n := c.nodes[idx].next
	c.nodes[p].next = n
	c.nodes[n].prev = p
}

func (c *LRUCache) appendTail(idx int32) {
	tail := c.nodes[0].prev
	c.nodes[idx].prev = tail
	c.nodes[idx].next = 0
	c.nodes[tail].next = idx
	c.nodes[0].prev = idx
}

func (c *LRUCache) Access(key int64) {
	if idx, ok := c.index[key]; ok {
		c.hits++
		if c.nodes[0].prev != idx {
			c.unlink(idx)
			c.appendTail(idx)
		}
		return
	}
	c.misses++
	var idx int32
	if c.size < capacity {
		c.size++
		idx = c.size
	} else {
		idx = c.nodes[0].next
		delete(c.index, c.nodes[idx].key)
		c.unlink(idx)
	}
	c.nodes[idx].key = key
	c.nodes[idx].val = key * key
	c.index[key] = idx
	c.appendTail(idx)
}

func main() {
	c := newLRUCache()
	var seed int64 = 91
	for i := 0; i < 200000; i++ {
		seed = nextSeed(seed)
		var key int64
		if (seed>>4)%10 < 8 {
			key = pick(seed, 900)
		} else {
			key = pick(seed, 20000)
		}
		c.Access(key)
	}
	var held int64
	for p := c.nodes[0].next; p != 0; p = c.nodes[p].next {
		held = mix(held, c.nodes[p].key)
	}
	fmt.Printf("%d %d %d %d\n", c.hits, c.misses, c.size, held)
}
