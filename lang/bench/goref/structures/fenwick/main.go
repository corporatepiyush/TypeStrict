package main

import "fmt"

const (
	treeSize = 100000
	numSteps = 400000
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

type fenwick [treeSize + 1]int64

func (t *fenwick) add(i int, d int64) {
	for ; i <= treeSize; i += i & -i {
		t[i] += d
	}
}

func (t *fenwick) prefix(i int) int64 {
	var total int64
	for ; i > 0; i &= i - 1 {
		total += t[i]
	}
	return total
}

func main() {
	var t fenwick
	seed := int64(37)
	var seen int64
	for i := 0; i < numSteps; i++ {
		a := nextSeed(seed)
		b := nextSeed(a)
		at := int(pick(a, treeSize)) + 1
		to := int(pick(b, treeSize)) + 1
		if (a>>3)%2 == 0 {
			t.add(at, pick(b, 1000))
		} else {
			hi, lo := at, to
			if hi < lo {
				hi, lo = lo, hi
			}
			seen = mix(seen, t.prefix(hi)-t.prefix(lo))
		}
		seed = b
	}
	fmt.Printf("%d %d\n", t.prefix(treeSize), seen)
}
