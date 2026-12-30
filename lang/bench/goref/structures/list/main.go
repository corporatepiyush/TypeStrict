package main

import (
	"fmt"
	"slices"
)

const (
	mixMul = 131
	mixMod = 1000000007
)

func mix(h, v int64) int64 {
	return (h*mixMul + v) % mixMod
}

func main() {
	const n = 20000
	xs := make([]int32, n)
	for i := 0; i < n; i++ {
		v := int64(n - i)
		xs[i] = int32((v * 7919) % 10007)
	}
	moved := make([]int32, n)
	evens := make([]int32, 0, n)
	sorted := make([]int32, 500)

	var hash int64
	for k := int32(0); k <= 300; k++ {
		cut := int((int64(k) * 131) % 5000)
		copy(moved, xs[cut:])
		copy(moved[n-cut:], xs[:cut])

		evens = evens[:0]
		for _, x := range moved {
			if x&1 == 0 {
				evens = append(evens, x+k)
			}
		}
		var sum int64
		for _, x := range evens {
			sum += int64(x)
		}

		copy(sorted, moved[:500])
		slices.Sort(sorted)
		found := int64(-1)
		for _, x := range sorted {
			if k < x {
				found = int64(x)
				break
			}
		}

		hash = mix(mix(mix(hash, sum), found), int64(moved[cut]))
		xs, moved = moved, xs
	}

	fmt.Printf("%d %d\n", len(xs), hash)
}
