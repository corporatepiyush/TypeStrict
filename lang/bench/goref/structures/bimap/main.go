package main

import (
	"fmt"
	"slices"
)

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) % 2147483648
}

func pick(seed, r int64) int64 {
	return (seed >> 8) % r
}

func mix(h, v int64) int64 {
	return (h*131 + v) % 1000000007
}

type biMap struct {
	forward map[int64]int64
	back    map[int64]int64
}

func newBiMap(hint int) biMap {
	return biMap{
		forward: make(map[int64]int64, hint),
		back:    make(map[int64]int64, hint),
	}
}

func (b *biMap) unbind(key int64) {
	if v, ok := b.forward[key]; ok {
		delete(b.forward, key)
		delete(b.back, v)
	}
}

func (b *biMap) bind(key, value int64) {
	b.unbind(key)
	if prevKey, ok := b.back[value]; ok {
		b.unbind(prevKey)
	}
	b.forward[key] = value
	b.back[value] = key
}

func hashMapOrdered(m map[int64]int64) int64 {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var h int64
	for _, k := range keys {
		h = mix(mix(h, k), m[k])
	}
	return h
}

func main() {
	b := newBiMap(4096)
	seed := int64(71)
	for i := 0; i < 50000; i++ {
		a := nextSeed(seed)
		c := nextSeed(a)
		key := pick(a, 4000)
		value := pick(c, 4000)
		if (c>>3)%5 == 0 {
			b.unbind(key)
		} else {
			b.bind(key, value)
		}
		seed = c
	}
	forwardHash := hashMapOrdered(b.forward)
	backHash := hashMapOrdered(b.back)
	fmt.Printf("%d %d %d %d\n", len(b.forward), len(b.back), forwardHash, backHash)
}
