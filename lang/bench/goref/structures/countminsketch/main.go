package main

import "fmt"

const (
	width   = 8192
	depth   = 4
	steps   = 200000
	maxKeys = 8000
)

func splitmixHash(value, seed int64) uint64 {
	const (
		a = uint64(0x9e3779b97f4a7c15)
		b = uint64(0xbf58476d1ce4e5b9)
		c = uint64(0x94d049bb133111eb)
	)
	z := uint64(value) + (uint64(seed)+1)*a
	z = (z ^ (z >> 30)) * b
	z = (z ^ (z >> 27)) * c
	return z ^ (z >> 31)
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) % 2147483648
}

func pick(seed, r int64) int64 {
	return (seed >> 8) % r
}

func mix(h, v int64) int64 {
	return (h*131 + v) % 1000000007
}

type countMinSketch [depth][width]int32

func (s *countMinSketch) add(x int64) {
	for row := 0; row < depth; row++ {
		col := (splitmixHash(x, int64(row)) >> 25) & (width - 1)
		s[row][col]++
	}
}

func (s *countMinSketch) estimate(x int64) int32 {
	best := int32(1000000000)
	for row := 0; row < depth; row++ {
		col := (splitmixHash(x, int64(row)) >> 25) & (width - 1)
		if c := s[row][col]; c < best {
			best = c
		}
	}
	return best
}

func main() {
	var sketch countMinSketch
	var exact [maxKeys]int32
	seed := int64(43)
	for i := 0; i < steps; i++ {
		s1 := nextSeed(seed)
		s2 := nextSeed(s1)
		x := (pick(s1, 5000) * pick(s2, 100)) >> 6
		sketch.add(x)
		exact[x]++
		seed = s2
	}

	var total, hash int64
	distinct := 0
	under := 0
	far := 0
	for x := int64(0); x < maxKeys; x++ {
		real := exact[x]
		guess := sketch.estimate(x)
		total += int64(real)
		if real > 0 {
			distinct++
		}
		if guess < real {
			under++
		}
		if guess-real > 200 {
			far++
		}
		hash = mix(hash, int64(real))
	}
	fmt.Printf("total=%d distinct=%d exact=%d under=%d within=%t\n", total, distinct, hash, under, far < 10)
}
