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
	m := make(map[int32][]int32)
	var seed int64 = 5

	for i := 0; i < 60000; i++ {
		seed = nextSeed(seed)
		key := int32(pick(seed, 3000))
		val := int32((seed >> 5) % 17)
		if (seed>>3)%5 == 0 {
			if vs, ok := m[key]; ok {
				n := 0
				for _, x := range vs {
					if x != val {
						vs[n] = x
						n++
					}
				}
				if n == 0 {
					delete(m, key)
				} else {
					m[key] = vs[:n]
				}
			}
		} else {
			m[key] = append(m[key], val)
		}
	}

	keys := make([]int32, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var count int
	var hash int64
	for _, k := range keys {
		vs := m[k]
		count += len(vs)
		hash = mix(hash, int64(k))
		for _, v := range vs {
			hash = mix(hash, int64(v))
		}
	}

	fmt.Printf("%d %d %d\n", len(m), count, hash)
}
