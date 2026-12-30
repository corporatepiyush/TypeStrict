package main

import "fmt"

const bi3b uint32 = 0xe994

func runBitwiseAnd() int64 {
	acc := int64(4294967296)
	for i := int64(0); i < 600000; i++ {
		acc &= i
	}
	return acc
}

func bitsInByte(b uint32) int {
	c := 0
	for m := uint32(1); m < 0x100; m <<= 1 {
		if b&m != 0 {
			c++
		}
	}
	return c
}

func runBitsInByte() int64 {
	var sum int64
	for x := 0; x < 350; x++ {
		for y := uint32(0); y < 256; y++ {
			sum += int64(bitsInByte(y))
		}
	}
	return sum
}

func fast3BitLookup(b uint32) uint32 {
	c := (bi3b >> ((b << 1) & 14)) & 3
	c += (bi3b >> ((b >> 2) & 14)) & 3
	c += (bi3b >> ((b >> 5) & 6)) & 3
	return c
}

func runFast3Bit() int64 {
	var sum int64
	for x := 0; x < 500; x++ {
		for y := uint32(0); y < 256; y++ {
			sum += int64(fast3BitLookup(y))
		}
	}
	return sum
}

func main() {
	var andSum, bitsSum, fast3Sum int64
	valid := true
	for iter := 0; iter < 200; iter++ {
		a := runBitwiseAnd()
		b := runBitsInByte()
		c := runFast3Bit()
		valid = valid && a == 0 && b == 358400 && c == 512000
		andSum += a
		bitsSum += b
		fast3Sum += c
	}
	fmt.Println(andSum, bitsSum, fast3Sum, valid)
}
