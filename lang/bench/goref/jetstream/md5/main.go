package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
)

func block(a0, b0, c0, d0 uint32, p []byte) (uint32, uint32, uint32, uint32) {
	_ = p[63]
	x0 := binary.LittleEndian.Uint32(p[0:])
	x1 := binary.LittleEndian.Uint32(p[4:])
	x2 := binary.LittleEndian.Uint32(p[8:])
	x3 := binary.LittleEndian.Uint32(p[12:])
	x4 := binary.LittleEndian.Uint32(p[16:])
	x5 := binary.LittleEndian.Uint32(p[20:])
	x6 := binary.LittleEndian.Uint32(p[24:])
	x7 := binary.LittleEndian.Uint32(p[28:])
	x8 := binary.LittleEndian.Uint32(p[32:])
	x9 := binary.LittleEndian.Uint32(p[36:])
	x10 := binary.LittleEndian.Uint32(p[40:])
	x11 := binary.LittleEndian.Uint32(p[44:])
	x12 := binary.LittleEndian.Uint32(p[48:])
	x13 := binary.LittleEndian.Uint32(p[52:])
	x14 := binary.LittleEndian.Uint32(p[56:])
	x15 := binary.LittleEndian.Uint32(p[60:])

	a, b, c, d := a0, b0, c0, d0

	// Round 1
	a = b + bits.RotateLeft32((((c^d)&b)^d)+(a+x0+0xd76aa478), 7)
	d = a + bits.RotateLeft32((((b^c)&a)^c)+(d+x1+0xe8c7b756), 12)
	c = d + bits.RotateLeft32((((a^b)&d)^b)+(c+x2+0x242070db), 17)
	b = c + bits.RotateLeft32((((d^a)&c)^a)+(b+x3+0xc1bdceee), 22)
	a = b + bits.RotateLeft32((((c^d)&b)^d)+(a+x4+0xf57c0faf), 7)
	d = a + bits.RotateLeft32((((b^c)&a)^c)+(d+x5+0x4787c62a), 12)
	c = d + bits.RotateLeft32((((a^b)&d)^b)+(c+x6+0xa8304613), 17)
	b = c + bits.RotateLeft32((((d^a)&c)^a)+(b+x7+0xfd469501), 22)
	a = b + bits.RotateLeft32((((c^d)&b)^d)+(a+x8+0x698098d8), 7)
	d = a + bits.RotateLeft32((((b^c)&a)^c)+(d+x9+0x8b44f7af), 12)
	c = d + bits.RotateLeft32((((a^b)&d)^b)+(c+x10+0xffff5bb1), 17)
	b = c + bits.RotateLeft32((((d^a)&c)^a)+(b+x11+0x895cd7be), 22)
	a = b + bits.RotateLeft32((((c^d)&b)^d)+(a+x12+0x6b901122), 7)
	d = a + bits.RotateLeft32((((b^c)&a)^c)+(d+x13+0xfd987193), 12)
	c = d + bits.RotateLeft32((((a^b)&d)^b)+(c+x14+0xa679438e), 17)
	b = c + bits.RotateLeft32((((d^a)&c)^a)+(b+x15+0x49b40821), 22)

	// Round 2
	a = b + bits.RotateLeft32((((b^c)&d)^c)+(a+x1+0xf61e2562), 5)
	d = a + bits.RotateLeft32((((a^b)&c)^b)+(d+x6+0xc040b340), 9)
	c = d + bits.RotateLeft32((((d^a)&b)^a)+(c+x11+0x265e5a51), 14)
	b = c + bits.RotateLeft32((((c^d)&a)^d)+(b+x0+0xe9b6c7aa), 20)
	a = b + bits.RotateLeft32((((b^c)&d)^c)+(a+x5+0xd62f105d), 5)
	d = a + bits.RotateLeft32((((a^b)&c)^b)+(d+x10+0x02441453), 9)
	c = d + bits.RotateLeft32((((d^a)&b)^a)+(c+x15+0xd8a1e681), 14)
	b = c + bits.RotateLeft32((((c^d)&a)^d)+(b+x4+0xe7d3fbc8), 20)
	a = b + bits.RotateLeft32((((b^c)&d)^c)+(a+x9+0x21e1cde6), 5)
	d = a + bits.RotateLeft32((((a^b)&c)^b)+(d+x14+0xc33707d6), 9)
	c = d + bits.RotateLeft32((((d^a)&b)^a)+(c+x3+0xf4d50d87), 14)
	b = c + bits.RotateLeft32((((c^d)&a)^d)+(b+x8+0x455a14ed), 20)
	a = b + bits.RotateLeft32((((b^c)&d)^c)+(a+x13+0xa9e3e905), 5)
	d = a + bits.RotateLeft32((((a^b)&c)^b)+(d+x2+0xfcefa3f8), 9)
	c = d + bits.RotateLeft32((((d^a)&b)^a)+(c+x7+0x676f02d9), 14)
	b = c + bits.RotateLeft32((((c^d)&a)^d)+(b+x12+0x8d2a4c8a), 20)

	// Round 3
	a = b + bits.RotateLeft32((b^c^d)+(a+x5+0xfffa3942), 4)
	d = a + bits.RotateLeft32((a^b^c)+(d+x8+0x8771f681), 11)
	c = d + bits.RotateLeft32((d^a^b)+(c+x11+0x6d9d6122), 16)
	b = c + bits.RotateLeft32((c^d^a)+(b+x14+0xfde5380c), 23)
	a = b + bits.RotateLeft32((b^c^d)+(a+x1+0xa4beea44), 4)
	d = a + bits.RotateLeft32((a^b^c)+(d+x4+0x4bdecfa9), 11)
	c = d + bits.RotateLeft32((d^a^b)+(c+x7+0xf6bb4b60), 16)
	b = c + bits.RotateLeft32((c^d^a)+(b+x10+0xbebfbc70), 23)
	a = b + bits.RotateLeft32((b^c^d)+(a+x13+0x289b7ec6), 4)
	d = a + bits.RotateLeft32((a^b^c)+(d+x0+0xeaa127fa), 11)
	c = d + bits.RotateLeft32((d^a^b)+(c+x3+0xd4ef3085), 16)
	b = c + bits.RotateLeft32((c^d^a)+(b+x6+0x04881d05), 23)
	a = b + bits.RotateLeft32((b^c^d)+(a+x9+0xd9d4d039), 4)
	d = a + bits.RotateLeft32((a^b^c)+(d+x12+0xe6db99e5), 11)
	c = d + bits.RotateLeft32((d^a^b)+(c+x15+0x1fa27cf8), 16)
	b = c + bits.RotateLeft32((c^d^a)+(b+x2+0xc4ac5665), 23)

	// Round 4
	a = b + bits.RotateLeft32((c^(b|^d))+(a+x0+0xf4292244), 6)
	d = a + bits.RotateLeft32((b^(a|^c))+(d+x7+0x432aff97), 10)
	c = d + bits.RotateLeft32((a^(d|^b))+(c+x14+0xab9423a7), 15)
	b = c + bits.RotateLeft32((d^(c|^a))+(b+x5+0xfc93a039), 21)
	a = b + bits.RotateLeft32((c^(b|^d))+(a+x12+0x655b59c3), 6)
	d = a + bits.RotateLeft32((b^(a|^c))+(d+x3+0x8f0ccc92), 10)
	c = d + bits.RotateLeft32((a^(d|^b))+(c+x10+0xffeff47d), 15)
	b = c + bits.RotateLeft32((d^(c|^a))+(b+x1+0x85845dd1), 21)
	a = b + bits.RotateLeft32((c^(b|^d))+(a+x8+0x6fa87e4f), 6)
	d = a + bits.RotateLeft32((b^(a|^c))+(d+x15+0xfe2ce6e0), 10)
	c = d + bits.RotateLeft32((a^(d|^b))+(c+x6+0xa3014314), 15)
	b = c + bits.RotateLeft32((d^(c|^a))+(b+x13+0x4e0811a1), 21)
	a = b + bits.RotateLeft32((c^(b|^d))+(a+x4+0xf7537e82), 6)
	d = a + bits.RotateLeft32((b^(a|^c))+(d+x11+0xbd3af235), 10)
	c = d + bits.RotateLeft32((a^(d|^b))+(c+x2+0x2ad7d2bb), 15)
	b = c + bits.RotateLeft32((d^(c|^a))+(b+x9+0xeb86d391), 21)

	return a0 + a, b0 + b, c0 + c, d0 + d
}

func digest(msg []byte) [16]byte {
	var a uint32 = 0x67452301
	var b uint32 = 0xefcdab89
	var c uint32 = 0x98badcfe
	var d uint32 = 0x10325476

	totalLen := len(msg)
	p := msg
	for len(p) >= 64 {
		a, b, c, d = block(a, b, c, d, p[:64])
		p = p[64:]
	}

	var tail [64]byte
	n := copy(tail[:], p)
	tail[n] = 0x80
	if n >= 56 {
		a, b, c, d = block(a, b, c, d, tail[:])
		tail = [64]byte{}
	}
	binary.LittleEndian.PutUint64(tail[56:], uint64(totalLen)*8)
	a, b, c, d = block(a, b, c, d, tail[:])

	var out [16]byte
	binary.LittleEndian.PutUint32(out[0:], a)
	binary.LittleEndian.PutUint32(out[4:], b)
	binary.LittleEndian.PutUint32(out[8:], c)
	binary.LittleEndian.PutUint32(out[12:], d)
	return out
}

func main() {
	abc := digest([]byte("abc"))

	var buf [64]byte
	seed := []byte("seed")
	copy(buf[0:4], seed)
	copy(buf[4:8], seed)
	copy(buf[8:12], seed)
	copy(buf[12:16], seed)
	d := digest(buf[:16])

	for i := 1; i < 50000; i++ {
		copy(buf[0:16], d[:])
		copy(buf[16:32], d[:])
		copy(buf[32:48], d[:])
		copy(buf[48:64], d[:])
		d = digest(buf[:64])
	}

	fmt.Printf("%s %s\n", hex.EncodeToString(abc[:]), hex.EncodeToString(d[:]))
}
