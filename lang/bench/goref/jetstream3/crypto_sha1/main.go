package main

import (
	"encoding/binary"
	"fmt"
	"math/bits"
)

const (
	k0 uint32 = 0x5a827999
	k1 uint32 = 0x6ed9eba1
	k2 uint32 = 0x8f1bbcdc
	k3 uint32 = 0xca62c1d6

	hexDigits = "0123456789abcdef"
)

type sha1State struct {
	h0, h1, h2, h3, h4 uint32
}

func compressBlocks(s *sha1State, data []byte) {
	var w [80]uint32
	h0, h1, h2, h3, h4 := s.h0, s.h1, s.h2, s.h3, s.h4

	for len(data) >= 64 {
		p := data[:64]
		_ = p[63]
		w[0] = binary.BigEndian.Uint32(p[0:4])
		w[1] = binary.BigEndian.Uint32(p[4:8])
		w[2] = binary.BigEndian.Uint32(p[8:12])
		w[3] = binary.BigEndian.Uint32(p[12:16])
		w[4] = binary.BigEndian.Uint32(p[16:20])
		w[5] = binary.BigEndian.Uint32(p[20:24])
		w[6] = binary.BigEndian.Uint32(p[24:28])
		w[7] = binary.BigEndian.Uint32(p[28:32])
		w[8] = binary.BigEndian.Uint32(p[32:36])
		w[9] = binary.BigEndian.Uint32(p[36:40])
		w[10] = binary.BigEndian.Uint32(p[40:44])
		w[11] = binary.BigEndian.Uint32(p[44:48])
		w[12] = binary.BigEndian.Uint32(p[48:52])
		w[13] = binary.BigEndian.Uint32(p[52:56])
		w[14] = binary.BigEndian.Uint32(p[56:60])
		w[15] = binary.BigEndian.Uint32(p[60:64])

		for j := 16; j < 80; j += 4 {
			w[j] = bits.RotateLeft32(w[j-3]^w[j-8]^w[j-14]^w[j-16], 1)
			w[j+1] = bits.RotateLeft32(w[j-2]^w[j-7]^w[j-13]^w[j-15], 1)
			w[j+2] = bits.RotateLeft32(w[j-1]^w[j-6]^w[j-12]^w[j-14], 1)
			w[j+3] = bits.RotateLeft32(w[j]^w[j-5]^w[j-11]^w[j-13], 1)
		}

		a, b, c, d, e := h0, h1, h2, h3, h4

		// Rounds 0..19 (5-way cycle eliminates register shift moves).
		for j := 0; j < 20; j += 5 {
			e += bits.RotateLeft32(a, 5) + (d ^ (b & (c ^ d))) + w[j] + k0
			b = bits.RotateLeft32(b, 30)

			d += bits.RotateLeft32(e, 5) + (c ^ (a & (b ^ c))) + w[j+1] + k0
			a = bits.RotateLeft32(a, 30)

			c += bits.RotateLeft32(d, 5) + (b ^ (e & (a ^ b))) + w[j+2] + k0
			e = bits.RotateLeft32(e, 30)

			b += bits.RotateLeft32(c, 5) + (a ^ (d & (e ^ a))) + w[j+3] + k0
			d = bits.RotateLeft32(d, 30)

			a += bits.RotateLeft32(b, 5) + (e ^ (c & (d ^ e))) + w[j+4] + k0
			c = bits.RotateLeft32(c, 30)
		}

		// Rounds 20..39
		for j := 20; j < 40; j += 5 {
			e += bits.RotateLeft32(a, 5) + (b ^ c ^ d) + w[j] + k1
			b = bits.RotateLeft32(b, 30)

			d += bits.RotateLeft32(e, 5) + (a ^ b ^ c) + w[j+1] + k1
			a = bits.RotateLeft32(a, 30)

			c += bits.RotateLeft32(d, 5) + (e ^ a ^ b) + w[j+2] + k1
			e = bits.RotateLeft32(e, 30)

			b += bits.RotateLeft32(c, 5) + (d ^ e ^ a) + w[j+3] + k1
			d = bits.RotateLeft32(d, 30)

			a += bits.RotateLeft32(b, 5) + (c ^ d ^ e) + w[j+4] + k1
			c = bits.RotateLeft32(c, 30)
		}

		// Rounds 40..59
		for j := 40; j < 60; j += 5 {
			e += bits.RotateLeft32(a, 5) + ((b & c) | (d & (b | c))) + w[j] + k2
			b = bits.RotateLeft32(b, 30)

			d += bits.RotateLeft32(e, 5) + ((a & b) | (c & (a | b))) + w[j+1] + k2
			a = bits.RotateLeft32(a, 30)

			c += bits.RotateLeft32(d, 5) + ((e & a) | (b & (e | a))) + w[j+2] + k2
			e = bits.RotateLeft32(e, 30)

			b += bits.RotateLeft32(c, 5) + ((d & e) | (a & (d | e))) + w[j+3] + k2
			d = bits.RotateLeft32(d, 30)

			a += bits.RotateLeft32(b, 5) + ((c & d) | (e & (c | d))) + w[j+4] + k2
			c = bits.RotateLeft32(c, 30)
		}

		// Rounds 60..79
		for j := 60; j < 80; j += 5 {
			e += bits.RotateLeft32(a, 5) + (b ^ c ^ d) + w[j] + k3
			b = bits.RotateLeft32(b, 30)

			d += bits.RotateLeft32(e, 5) + (a ^ b ^ c) + w[j+1] + k3
			a = bits.RotateLeft32(a, 30)

			c += bits.RotateLeft32(d, 5) + (e ^ a ^ b) + w[j+2] + k3
			e = bits.RotateLeft32(e, 30)

			b += bits.RotateLeft32(c, 5) + (d ^ e ^ a) + w[j+3] + k3
			d = bits.RotateLeft32(d, 30)

			a += bits.RotateLeft32(b, 5) + (c ^ d ^ e) + w[j+4] + k3
			c = bits.RotateLeft32(c, 30)
		}

		h0 += a
		h1 += b
		h2 += c
		h3 += d
		h4 += e
		data = data[64:]
	}

	s.h0, s.h1, s.h2, s.h3, s.h4 = h0, h1, h2, h3, h4
}

func writeHexWord(dst []byte, v uint32) {
	_ = dst[7]
	dst[0] = hexDigits[(v>>28)&0xf]
	dst[1] = hexDigits[(v>>24)&0xf]
	dst[2] = hexDigits[(v>>20)&0xf]
	dst[3] = hexDigits[(v>>16)&0xf]
	dst[4] = hexDigits[(v>>12)&0xf]
	dst[5] = hexDigits[(v>>8)&0xf]
	dst[6] = hexDigits[(v>>4)&0xf]
	dst[7] = hexDigits[v&0xf]
}

func sha1Hex(msg []byte) string {
	s := sha1State{
		h0: 0x67452301,
		h1: 0xefcdab89,
		h2: 0x98badcfe,
		h3: 0x10325476,
		h4: 0xc3d2e1f0,
	}

	totalLen := uint64(len(msg))
	fullLen := len(msg) &^ 63
	if fullLen > 0 {
		compressBlocks(&s, msg[:fullLen])
	}

	var tail [128]byte
	rem := copy(tail[:], msg[fullLen:])
	tail[rem] = 0x80
	padLen := 64
	if rem >= 56 {
		padLen = 128
	}
	binary.BigEndian.PutUint64(tail[padLen-8:padLen], totalLen*8)
	compressBlocks(&s, tail[:padLen])

	var hexBuf [40]byte
	writeHexWord(hexBuf[0:8], s.h0)
	writeHexWord(hexBuf[8:16], s.h1)
	writeHexWord(hexBuf[16:24], s.h2)
	writeHexWord(hexBuf[24:32], s.h3)
	writeHexWord(hexBuf[32:40], s.h4)
	return string(hexBuf[:])
}

const baseText = "Two households, both alike in dignity,\n" +
	"In fair Verona, where we lay our scene,\n" +
	"From ancient grudge break to new mutiny,\n" +
	"Where civil blood makes civil hands unclean.\n" +
	"From forth the fatal loins of these two foes\n" +
	"A pair of star-cross'd lovers take their life;\n" +
	"Whole misadventured piteous overthrows\n" +
	"Do with their death bury their parents' strife.\n" +
	"The fearful passage of their death-mark'd love,\n" +
	"And the continuance of their parents' rage,\n" +
	"Which, but their children's end, nought could remove,\n" +
	"Is now the two hours' traffic of our stage;\n" +
	"The which if you with patient ears attend,\n" +
	"What here shall miss, our toil shall strive to mend."

const (
	expectedAbc   = "a9993e364706816aba3e25717850c26c9cd0d89d"
	expectedPlain = "2524d264def74cce2498bf112bedf00e6c0b796d"
)

func main() {
	plainBytes := []byte(baseText)
	for i := 0; i < 4; i++ {
		plainBytes = append(plainBytes, plainBytes...)
	}

	abcDigest := sha1Hex([]byte("abc"))
	var last string
	matched := 0
	for iter := 0; iter < 1500; iter++ {
		last = sha1Hex(plainBytes)
		if last == expectedPlain {
			matched++
		}
	}
	valid := abcDigest == expectedAbc && matched == 1500
	fmt.Println(abcDigest, last, matched, valid)
}
