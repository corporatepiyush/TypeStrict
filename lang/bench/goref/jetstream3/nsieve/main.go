package main

import "fmt"

func nsieveBool(m int, flags []bool) int64 {
	flags = flags[:m+1]
	for i := range flags {
		flags[i] = true
	}
	var count int64
	n := uint(len(flags))
	for i := uint(2); i < n; i++ {
		if flags[i] {
			for k := i + i; k < n; k += i {
				flags[k] = false
			}
			count++
		}
	}
	return count
}

func runAccessNsieve(flags []bool) int64 {
	return nsieveBool(20000, flags) + nsieveBool(40000, flags) + nsieveBool(80000, flags)
}

func runNsieveBits(n uint, isPrime []uint32) (int64, int64) {
	m := uint(10000) << n
	size := (m + 31) >> 5
	isPrime = isPrime[:size]
	for i := range isPrime {
		isPrime[i] = 0xffffffff
	}
	limit := uint(len(isPrime)) << 5
	if m < limit {
		limit = m
	}
	var count int64
	for i := uint(2); i < limit; i++ {
		if isPrime[i>>5]&(uint32(1)<<(i&31)) != 0 {
			for j := i + i; j < limit; j += i {
				isPrime[j>>5] &^= uint32(1) << (j & 31)
			}
			count++
		}
	}
	var wordSum int64
	for _, w := range isPrime {
		wordSum += int64(int32(w))
	}
	return count, wordSum
}

func main() {
	flagsBuf := make([]bool, 80001)
	bitsBuf := make([]uint32, ((10000<<4)+31)>>5)

	var byteTotal, bitsCount, bitsChecksum int64
	valid := true
	for iter := 0; iter < 80; iter++ {
		b := runAccessNsieve(flagsBuf)
		cnt, sum := runNsieveBits(4, bitsBuf)
		valid = valid && b == 14302 && sum == -1286749544853
		byteTotal += b
		bitsCount = cnt
		bitsChecksum = sum
	}
	fmt.Println(byteTotal, bitsCount, bitsChecksum, valid)
}
