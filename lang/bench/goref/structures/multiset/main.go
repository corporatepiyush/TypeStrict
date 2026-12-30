package main

import (
	"fmt"
	"slices"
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

func main() {
	counts := make(map[int32]int32)
	var total int64
	var seed int64 = 3

	for i := 0; i < 100000; i++ {
		seed = nextSeed(seed)
		key := int32(pick(seed, 2000))
		what := (seed >> 3) % 3
		if what == 0 {
			if n, ok := counts[key]; ok {
				if n <= 1 {
					delete(counts, key)
				} else {
					counts[key] = n - 1
				}
				total--
			}
		} else {
			counts[key] += int32(what)
			total += what
		}
	}

	keys := make([]int32, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var hash int64
	var top int32
	for _, k := range keys {
		v := counts[k]
		hash = mix(mix(hash, int64(k)), int64(v))
		if v > top {
			top = v
		}
	}

	fmt.Printf("%d %d %d %d\n", total, len(counts), top, hash)
}
