package main

import (
	"encoding/binary"
	"fmt"
	"math/bits"
)

const (
	padBitU32 uint32 = 0x80000000
	ipadXor   uint32 = 0x36363636
	opadXor   uint32 = 0x5c5c5c5c

	hexDigits = "0123456789abcdef"
)

var kTable = [64]uint32{
	0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
	0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
	0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
	0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
	0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
	0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
	0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
	0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
}

type shaState [8]uint32

var shaInit = shaState{
	0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
	0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
}

// SJCL rolling 16-word SHA-256 block compression: in-place state update, zero register spills.
func compress(s *shaState, w *[16]uint32) {
	a, b, c, d := s[0], s[1], s[2], s[3]
	e, f, g, h := s[4], s[5], s[6], s[7]

	var t1, x, y uint32

	// Rounds 0..7
	t1 = h + (bits.RotateLeft32(e, 26) ^ bits.RotateLeft32(e, 21) ^ bits.RotateLeft32(e, 7)) + (g ^ (e & (f ^ g))) + 0x428a2f98 + w[0]
	d += t1
	h = t1 + (bits.RotateLeft32(a, 30) ^ bits.RotateLeft32(a, 19) ^ bits.RotateLeft32(a, 10)) + ((a & b) ^ (c & (a ^ b)))

	t1 = g + (bits.RotateLeft32(d, 26) ^ bits.RotateLeft32(d, 21) ^ bits.RotateLeft32(d, 7)) + (f ^ (d & (e ^ f))) + 0x71374491 + w[1]
	c += t1
	g = t1 + (bits.RotateLeft32(h, 30) ^ bits.RotateLeft32(h, 19) ^ bits.RotateLeft32(h, 10)) + ((h & a) ^ (b & (h ^ a)))

	t1 = f + (bits.RotateLeft32(c, 26) ^ bits.RotateLeft32(c, 21) ^ bits.RotateLeft32(c, 7)) + (e ^ (c & (d ^ e))) + 0xb5c0fbcf + w[2]
	b += t1
	f = t1 + (bits.RotateLeft32(g, 30) ^ bits.RotateLeft32(g, 19) ^ bits.RotateLeft32(g, 10)) + ((g & h) ^ (a & (g ^ h)))

	t1 = e + (bits.RotateLeft32(b, 26) ^ bits.RotateLeft32(b, 21) ^ bits.RotateLeft32(b, 7)) + (d ^ (b & (c ^ d))) + 0xe9b5dba5 + w[3]
	a += t1
	e = t1 + (bits.RotateLeft32(f, 30) ^ bits.RotateLeft32(f, 19) ^ bits.RotateLeft32(f, 10)) + ((f & g) ^ (h & (f ^ g)))

	t1 = d + (bits.RotateLeft32(a, 26) ^ bits.RotateLeft32(a, 21) ^ bits.RotateLeft32(a, 7)) + (c ^ (a & (b ^ c))) + 0x3956c25b + w[4]
	h += t1
	d = t1 + (bits.RotateLeft32(e, 30) ^ bits.RotateLeft32(e, 19) ^ bits.RotateLeft32(e, 10)) + ((e & f) ^ (g & (e ^ f)))

	t1 = c + (bits.RotateLeft32(h, 26) ^ bits.RotateLeft32(h, 21) ^ bits.RotateLeft32(h, 7)) + (b ^ (h & (a ^ b))) + 0x59f111f1 + w[5]
	g += t1
	c = t1 + (bits.RotateLeft32(d, 30) ^ bits.RotateLeft32(d, 19) ^ bits.RotateLeft32(d, 10)) + ((d & e) ^ (f & (d ^ e)))

	t1 = b + (bits.RotateLeft32(g, 26) ^ bits.RotateLeft32(g, 21) ^ bits.RotateLeft32(g, 7)) + (a ^ (g & (h ^ a))) + 0x923f82a4 + w[6]
	f += t1
	b = t1 + (bits.RotateLeft32(c, 30) ^ bits.RotateLeft32(c, 19) ^ bits.RotateLeft32(c, 10)) + ((c & d) ^ (e & (c ^ d)))

	t1 = a + (bits.RotateLeft32(f, 26) ^ bits.RotateLeft32(f, 21) ^ bits.RotateLeft32(f, 7)) + (h ^ (f & (g ^ h))) + 0xab1c5ed5 + w[7]
	e += t1
	a = t1 + (bits.RotateLeft32(b, 30) ^ bits.RotateLeft32(b, 19) ^ bits.RotateLeft32(b, 10)) + ((b & c) ^ (d & (b ^ c)))

	// Rounds 8..15
	t1 = h + (bits.RotateLeft32(e, 26) ^ bits.RotateLeft32(e, 21) ^ bits.RotateLeft32(e, 7)) + (g ^ (e & (f ^ g))) + 0xd807aa98 + w[8]
	d += t1
	h = t1 + (bits.RotateLeft32(a, 30) ^ bits.RotateLeft32(a, 19) ^ bits.RotateLeft32(a, 10)) + ((a & b) ^ (c & (a ^ b)))

	t1 = g + (bits.RotateLeft32(d, 26) ^ bits.RotateLeft32(d, 21) ^ bits.RotateLeft32(d, 7)) + (f ^ (d & (e ^ f))) + 0x12835b01 + w[9]
	c += t1
	g = t1 + (bits.RotateLeft32(h, 30) ^ bits.RotateLeft32(h, 19) ^ bits.RotateLeft32(h, 10)) + ((h & a) ^ (b & (h ^ a)))

	t1 = f + (bits.RotateLeft32(c, 26) ^ bits.RotateLeft32(c, 21) ^ bits.RotateLeft32(c, 7)) + (e ^ (c & (d ^ e))) + 0x243185be + w[10]
	b += t1
	f = t1 + (bits.RotateLeft32(g, 30) ^ bits.RotateLeft32(g, 19) ^ bits.RotateLeft32(g, 10)) + ((g & h) ^ (a & (g ^ h)))

	t1 = e + (bits.RotateLeft32(b, 26) ^ bits.RotateLeft32(b, 21) ^ bits.RotateLeft32(b, 7)) + (d ^ (b & (c ^ d))) + 0x550c7dc3 + w[11]
	a += t1
	e = t1 + (bits.RotateLeft32(f, 30) ^ bits.RotateLeft32(f, 19) ^ bits.RotateLeft32(f, 10)) + ((f & g) ^ (h & (f ^ g)))

	t1 = d + (bits.RotateLeft32(a, 26) ^ bits.RotateLeft32(a, 21) ^ bits.RotateLeft32(a, 7)) + (c ^ (a & (b ^ c))) + 0x72be5d74 + w[12]
	h += t1
	d = t1 + (bits.RotateLeft32(e, 30) ^ bits.RotateLeft32(e, 19) ^ bits.RotateLeft32(e, 10)) + ((e & f) ^ (g & (e ^ f)))

	t1 = c + (bits.RotateLeft32(h, 26) ^ bits.RotateLeft32(h, 21) ^ bits.RotateLeft32(h, 7)) + (b ^ (h & (a ^ b))) + 0x80deb1fe + w[13]
	g += t1
	c = t1 + (bits.RotateLeft32(d, 30) ^ bits.RotateLeft32(d, 19) ^ bits.RotateLeft32(d, 10)) + ((d & e) ^ (f & (d ^ e)))

	t1 = b + (bits.RotateLeft32(g, 26) ^ bits.RotateLeft32(g, 21) ^ bits.RotateLeft32(g, 7)) + (a ^ (g & (h ^ a))) + 0x9bdc06a7 + w[14]
	f += t1
	b = t1 + (bits.RotateLeft32(c, 30) ^ bits.RotateLeft32(c, 19) ^ bits.RotateLeft32(c, 10)) + ((c & d) ^ (e & (c ^ d)))

	t1 = a + (bits.RotateLeft32(f, 26) ^ bits.RotateLeft32(f, 21) ^ bits.RotateLeft32(f, 7)) + (h ^ (f & (g ^ h))) + 0xc19bf174 + w[15]
	e += t1
	a = t1 + (bits.RotateLeft32(b, 30) ^ bits.RotateLeft32(b, 19) ^ bits.RotateLeft32(b, 10)) + ((b & c) ^ (d & (b ^ c)))

	// Rounds 16..63: 3 iterations of 16 rolling-schedule rounds.
	for base := 16; base < 64; base += 16 {
		k := kTable[base : base+16]
		_ = k[15]

		x, y = w[1], w[14]
		w[0] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[9] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = h + (bits.RotateLeft32(e, 26) ^ bits.RotateLeft32(e, 21) ^ bits.RotateLeft32(e, 7)) + (g ^ (e & (f ^ g))) + k[0] + w[0]
		d += t1
		h = t1 + (bits.RotateLeft32(a, 30) ^ bits.RotateLeft32(a, 19) ^ bits.RotateLeft32(a, 10)) + ((a & b) ^ (c & (a ^ b)))

		x, y = w[2], w[15]
		w[1] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[10] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = g + (bits.RotateLeft32(d, 26) ^ bits.RotateLeft32(d, 21) ^ bits.RotateLeft32(d, 7)) + (f ^ (d & (e ^ f))) + k[1] + w[1]
		c += t1
		g = t1 + (bits.RotateLeft32(h, 30) ^ bits.RotateLeft32(h, 19) ^ bits.RotateLeft32(h, 10)) + ((h & a) ^ (b & (h ^ a)))

		x, y = w[3], w[0]
		w[2] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[11] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = f + (bits.RotateLeft32(c, 26) ^ bits.RotateLeft32(c, 21) ^ bits.RotateLeft32(c, 7)) + (e ^ (c & (d ^ e))) + k[2] + w[2]
		b += t1
		f = t1 + (bits.RotateLeft32(g, 30) ^ bits.RotateLeft32(g, 19) ^ bits.RotateLeft32(g, 10)) + ((g & h) ^ (a & (g ^ h)))

		x, y = w[4], w[1]
		w[3] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[12] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = e + (bits.RotateLeft32(b, 26) ^ bits.RotateLeft32(b, 21) ^ bits.RotateLeft32(b, 7)) + (d ^ (b & (c ^ d))) + k[3] + w[3]
		a += t1
		e = t1 + (bits.RotateLeft32(f, 30) ^ bits.RotateLeft32(f, 19) ^ bits.RotateLeft32(f, 10)) + ((f & g) ^ (h & (f ^ g)))

		x, y = w[5], w[2]
		w[4] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[13] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = d + (bits.RotateLeft32(a, 26) ^ bits.RotateLeft32(a, 21) ^ bits.RotateLeft32(a, 7)) + (c ^ (a & (b ^ c))) + k[4] + w[4]
		h += t1
		d = t1 + (bits.RotateLeft32(e, 30) ^ bits.RotateLeft32(e, 19) ^ bits.RotateLeft32(e, 10)) + ((e & f) ^ (g & (e ^ f)))

		x, y = w[6], w[3]
		w[5] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[14] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = c + (bits.RotateLeft32(h, 26) ^ bits.RotateLeft32(h, 21) ^ bits.RotateLeft32(h, 7)) + (b ^ (h & (a ^ b))) + k[5] + w[5]
		g += t1
		c = t1 + (bits.RotateLeft32(d, 30) ^ bits.RotateLeft32(d, 19) ^ bits.RotateLeft32(d, 10)) + ((d & e) ^ (f & (d ^ e)))

		x, y = w[7], w[4]
		w[6] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[15] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = b + (bits.RotateLeft32(g, 26) ^ bits.RotateLeft32(g, 21) ^ bits.RotateLeft32(g, 7)) + (a ^ (g & (h ^ a))) + k[6] + w[6]
		f += t1
		b = t1 + (bits.RotateLeft32(c, 30) ^ bits.RotateLeft32(c, 19) ^ bits.RotateLeft32(c, 10)) + ((c & d) ^ (e & (c ^ d)))

		x, y = w[8], w[5]
		w[7] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[0] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = a + (bits.RotateLeft32(f, 26) ^ bits.RotateLeft32(f, 21) ^ bits.RotateLeft32(f, 7)) + (h ^ (f & (g ^ h))) + k[7] + w[7]
		e += t1
		a = t1 + (bits.RotateLeft32(b, 30) ^ bits.RotateLeft32(b, 19) ^ bits.RotateLeft32(b, 10)) + ((b & c) ^ (d & (b ^ c)))

		x, y = w[9], w[6]
		w[8] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[1] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = h + (bits.RotateLeft32(e, 26) ^ bits.RotateLeft32(e, 21) ^ bits.RotateLeft32(e, 7)) + (g ^ (e & (f ^ g))) + k[8] + w[8]
		d += t1
		h = t1 + (bits.RotateLeft32(a, 30) ^ bits.RotateLeft32(a, 19) ^ bits.RotateLeft32(a, 10)) + ((a & b) ^ (c & (a ^ b)))

		x, y = w[10], w[7]
		w[9] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[2] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = g + (bits.RotateLeft32(d, 26) ^ bits.RotateLeft32(d, 21) ^ bits.RotateLeft32(d, 7)) + (f ^ (d & (e ^ f))) + k[9] + w[9]
		c += t1
		g = t1 + (bits.RotateLeft32(h, 30) ^ bits.RotateLeft32(h, 19) ^ bits.RotateLeft32(h, 10)) + ((h & a) ^ (b & (h ^ a)))

		x, y = w[11], w[8]
		w[10] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[3] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = f + (bits.RotateLeft32(c, 26) ^ bits.RotateLeft32(c, 21) ^ bits.RotateLeft32(c, 7)) + (e ^ (c & (d ^ e))) + k[10] + w[10]
		b += t1
		f = t1 + (bits.RotateLeft32(g, 30) ^ bits.RotateLeft32(g, 19) ^ bits.RotateLeft32(g, 10)) + ((g & h) ^ (a & (g ^ h)))

		x, y = w[12], w[9]
		w[11] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[4] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = e + (bits.RotateLeft32(b, 26) ^ bits.RotateLeft32(b, 21) ^ bits.RotateLeft32(b, 7)) + (d ^ (b & (c ^ d))) + k[11] + w[11]
		a += t1
		e = t1 + (bits.RotateLeft32(f, 30) ^ bits.RotateLeft32(f, 19) ^ bits.RotateLeft32(f, 10)) + ((f & g) ^ (h & (f ^ g)))

		x, y = w[13], w[10]
		w[12] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[5] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = d + (bits.RotateLeft32(a, 26) ^ bits.RotateLeft32(a, 21) ^ bits.RotateLeft32(a, 7)) + (c ^ (a & (b ^ c))) + k[12] + w[12]
		h += t1
		d = t1 + (bits.RotateLeft32(e, 30) ^ bits.RotateLeft32(e, 19) ^ bits.RotateLeft32(e, 10)) + ((e & f) ^ (g & (e ^ f)))

		x, y = w[14], w[11]
		w[13] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[6] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = c + (bits.RotateLeft32(h, 26) ^ bits.RotateLeft32(h, 21) ^ bits.RotateLeft32(h, 7)) + (b ^ (h & (a ^ b))) + k[13] + w[13]
		g += t1
		c = t1 + (bits.RotateLeft32(d, 30) ^ bits.RotateLeft32(d, 19) ^ bits.RotateLeft32(d, 10)) + ((d & e) ^ (f & (d ^ e)))

		x, y = w[15], w[12]
		w[14] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[7] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = b + (bits.RotateLeft32(g, 26) ^ bits.RotateLeft32(g, 21) ^ bits.RotateLeft32(g, 7)) + (a ^ (g & (h ^ a))) + k[14] + w[14]
		f += t1
		b = t1 + (bits.RotateLeft32(c, 30) ^ bits.RotateLeft32(c, 19) ^ bits.RotateLeft32(c, 10)) + ((c & d) ^ (e & (c ^ d)))

		x, y = w[0], w[13]
		w[15] += (bits.RotateLeft32(x, 25) ^ bits.RotateLeft32(x, 14) ^ (x >> 3)) + w[8] + (bits.RotateLeft32(y, 15) ^ bits.RotateLeft32(y, 13) ^ (y >> 10))
		t1 = a + (bits.RotateLeft32(f, 26) ^ bits.RotateLeft32(f, 21) ^ bits.RotateLeft32(f, 7)) + (h ^ (f & (g ^ h))) + k[15] + w[15]
		e += t1
		a = t1 + (bits.RotateLeft32(b, 30) ^ bits.RotateLeft32(b, 19) ^ bits.RotateLeft32(b, 10)) + ((b & c) ^ (d & (b ^ c)))
	}

	s[0] += a
	s[1] += b
	s[2] += c
	s[3] += d
	s[4] += e
	s[5] += f
	s[6] += g
	s[7] += h
}

func sha256Bytes(msg []byte) shaState {
	s := shaInit
	var blk [16]uint32
	totalLen := uint64(len(msg))
	off := 0
	for len(msg)-off >= 64 {
		p := msg[off : off+64]
		_ = p[63]
		for i := 0; i < 16; i++ {
			blk[i] = binary.BigEndian.Uint32(p[i*4:])
		}
		compress(&s, &blk)
		off += 64
	}
	var tail [128]byte
	rem := copy(tail[:], msg[off:])
	tail[rem] = 0x80
	padLen := 64
	if rem >= 56 {
		padLen = 128
	}
	binary.BigEndian.PutUint64(tail[padLen-8:padLen], totalLen*8)
	for i := 0; i < 16; i++ {
		blk[i] = binary.BigEndian.Uint32(tail[i*4:])
	}
	compress(&s, &blk)
	if padLen == 128 {
		for i := 0; i < 16; i++ {
			blk[i] = binary.BigEndian.Uint32(tail[64+i*4:])
		}
		compress(&s, &blk)
	}
	return s
}

func sha256WordsFrom(initState *shaState, prefixBits uint64, words []uint32, out *shaState) {
	totalBits := prefixBits + uint64(len(words))*32
	*out = *initState
	var blk [16]uint32
	for len(words) >= 16 {
		copy(blk[:], words[:16])
		compress(out, &blk)
		words = words[16:]
	}
	blk = [16]uint32{}
	n := copy(blk[:], words)
	blk[n] = padBitU32
	if n >= 14 {
		compress(out, &blk)
		blk = [16]uint32{}
	}
	blk[14] = uint32(totalBits >> 32)
	blk[15] = uint32(totalBits)
	compress(out, &blk)
}

func sha256State8From(initState, st, out *shaState, blk *[16]uint32) {
	*out = *initState
	blk[0], blk[1], blk[2], blk[3] = st[0], st[1], st[2], st[3]
	blk[4], blk[5], blk[6], blk[7] = st[4], st[5], st[6], st[7]
	blk[8] = padBitU32
	blk[9], blk[10], blk[11], blk[12], blk[13], blk[14] = 0, 0, 0, 0, 0, 0
	blk[15] = 768
	compress(out, blk)
}

type hmacCtx struct {
	ipad shaState
	opad shaState
}

func makeHmac(key []byte) hmacCtx {
	var kw [16]uint32
	if len(key) > 64 {
		h := sha256Bytes(key)
		copy(kw[:8], h[:])
	} else {
		var full [64]byte
		copy(full[:], key)
		for i := 0; i < 16; i++ {
			kw[i] = binary.BigEndian.Uint32(full[i*4:])
		}
	}
	var ipadBlk, opadBlk [16]uint32
	for i := 0; i < 16; i++ {
		ipadBlk[i] = kw[i] ^ ipadXor
		opadBlk[i] = kw[i] ^ opadXor
	}
	ctx := hmacCtx{ipad: shaInit, opad: shaInit}
	compress(&ctx.ipad, &ipadBlk)
	compress(&ctx.opad, &opadBlk)
	return ctx
}

func pbkdf2(password []byte, saltWords []uint32, count int, dkWords int, out []uint32) []uint32 {
	ctx := makeHmac(password)
	out = out[:dkWords]

	var saltBuf [16]uint32
	var saltWithK []uint32
	if len(saltWords)+1 <= len(saltBuf) {
		saltWithK = saltBuf[:len(saltWords)+1]
	} else {
		saltWithK = make([]uint32, len(saltWords)+1)
	}
	copy(saltWithK, saltWords)

	var inner, u, acc shaState
	var blk [16]uint32

	pos := 0
	for k := uint32(1); pos < dkWords; k++ {
		saltWithK[len(saltWords)] = k
		sha256WordsFrom(&ctx.ipad, 512, saltWithK, &inner)
		sha256State8From(&ctx.opad, &inner, &u, &blk)
		acc = u
		for g := 1; g < count; g++ {
			sha256State8From(&ctx.ipad, &u, &inner, &blk)
			sha256State8From(&ctx.opad, &inner, &u, &blk)
			acc[0] ^= u[0]
			acc[1] ^= u[1]
			acc[2] ^= u[2]
			acc[3] ^= u[3]
			acc[4] ^= u[4]
			acc[5] ^= u[5]
			acc[6] ^= u[6]
			acc[7] ^= u[7]
		}
		pos += copy(out[pos:], acc[:])
	}
	return out
}

func wordsToHex(words []uint32) string {
	buf := make([]byte, len(words)*8)
	for i, v := range words {
		o := i * 8
		dst := buf[o : o+8]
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
	return string(buf)
}

func main() {
	passwordBytes := []byte("b4db33f")
	initialSalt := []uint32{0xbadbeefb, 0xadbeef00}
	const expectedFirst = "5436c4c0d73e425a521f4a5a13e0fffe5cd957a823f435385fa0a75068a26803"

	var bufA, bufB [8]uint32
	firstDerived := pbkdf2(passwordBytes, initialSalt, 2048, 8, bufA[:])
	firstHex := wordsToHex(firstDerived)

	cur := firstDerived
	dst := bufB[:]
	for iter := 0; iter < 59; iter++ {
		next := pbkdf2(passwordBytes, cur, 2048, 8, dst)
		dst = cur
		cur = next
	}
	finalHex := wordsToHex(cur)
	valid := firstHex == expectedFirst
	fmt.Println(firstHex, finalHex, valid)
}
