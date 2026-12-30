package main

import "fmt"

const (
	numBits   = 1048576
	numWords  = numBits / 64
	numHashes = 7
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

func place(x, i int64) uint64 {
	return (splitmixHash(x, i) >> 20) & (numBits - 1)
}

type bloomFilter [numWords]uint64

func (f *bloomFilter) add(x int64) {
	for i := int64(0); i < numHashes; i++ {
		at := place(x, i)
		f[at>>6] |= uint64(1) << (at & 63)
	}
}

func (f *bloomFilter) maybe(x int64) bool {
	for i := int64(0); i < numHashes; i++ {
		at := place(x, i)
		if (f[at>>6] & (uint64(1) << (at & 63))) == 0 {
			return false
		}
	}
	return true
}

func main() {
	var f bloomFilter
	for i := int64(0); i < 100000; i++ {
		f.add(i * 3)
	}
	missed := 0
	for i := int64(0); i < 100000; i++ {
		if !f.maybe(i * 3) {
			missed++
		}
	}
	wrong := 0
	for i := int64(0); i < 100000; i++ {
		if f.maybe(i*3 + 1) {
			wrong++
		}
	}
	fmt.Printf("missed=%d wrong_within_1_percent=%t some_wrong=%t\n", missed, wrong < 1000, wrong > 100)
}
