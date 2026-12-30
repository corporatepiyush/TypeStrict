package main

import (
	"fmt"
	"math/bits"
)

const (
	limit = 4000000
	words = 62500
)

type bitSet []uint64

func newBitSet() bitSet {
	return make(bitSet, words)
}

func (s bitSet) has(i int) bool {
	return (s[i>>6] & (uint64(1) << (uint(i) & 63))) != 0
}

func (s bitSet) add(i int) {
	s[i>>6] |= uint64(1) << (uint(i) & 63)
}

func (s bitSet) count() int {
	total := 0
	for _, w := range s {
		total += bits.OnesCount64(w)
	}
	return total
}

func bitAnd(a, b bitSet) bitSet {
	out := make(bitSet, words)
	for i := 0; i < words; i++ {
		out[i] = a[i] & b[i]
	}
	return out
}

func bitOr(a, b bitSet) bitSet {
	out := make(bitSet, words)
	for i := 0; i < words; i++ {
		out[i] = a[i] | b[i]
	}
	return out
}

func bitAndNot(a, b bitSet) bitSet {
	out := make(bitSet, words)
	for i := 0; i < words; i++ {
		out[i] = a[i] &^ b[i]
	}
	return out
}

func every(step int) bitSet {
	s := newBitSet()
	for at := 0; at < limit; at += step {
		s.add(at)
	}
	return s
}

func main() {
	composite := newBitSet()
	composite.add(0)
	composite.add(1)
	for p := 2; p*p < limit; p++ {
		if !composite.has(p) {
			for at := p * p; at < limit; at += p {
				composite.add(at)
			}
		}
	}
	primes := limit - composite.count()
	sevens := every(7)
	thirds := every(3)
	shared := bitAnd(sevens, thirds).count()
	either := bitOr(sevens, thirds).count()
	only := bitAndNot(sevens, thirds).count()
	primeSevens := bitAndNot(sevens, composite).count()
	fmt.Printf("%d %d %d %d %d\n", primes, shared, either, only, primeSevens)
}
