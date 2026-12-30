package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

var sbox = [256]byte{
	0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76,
	0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0,
	0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15,
	0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75,
	0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84,
	0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf,
	0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8,
	0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2,
	0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73,
	0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb,
	0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79,
	0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08,
	0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
	0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e,
	0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf,
	0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
}

var rcon = [11]byte{0x00, 0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40, 0x80, 0x1b, 0x36}

type roundKeys [15][16]byte

func keyExpansion(key []byte, rk *roundKeys) int {
	nk := len(key) >> 2
	nr := nk + 6
	totalWords := 4 * (nr + 1)
	var w [240]byte
	copy(w[:], key)
	for i := nk; i < totalWords; i++ {
		prev := (i - 1) * 4
		back := (i - nk) * 4
		t0, t1, t2, t3 := w[prev], w[prev+1], w[prev+2], w[prev+3]
		rem := i % nk
		if rem == 0 {
			t0, t1, t2, t3 = sbox[t1]^rcon[i/nk], sbox[t2], sbox[t3], sbox[t0]
		} else if nk > 6 && rem == 4 {
			t0, t1, t2, t3 = sbox[t0], sbox[t1], sbox[t2], sbox[t3]
		}
		dst := i * 4
		w[dst] = w[back] ^ t0
		w[dst+1] = w[back+1] ^ t1
		w[dst+2] = w[back+2] ^ t2
		w[dst+3] = w[back+3] ^ t3
	}
	for r := 0; r <= nr; r++ {
		copy(rk[r][:], w[r*16:r*16+16])
	}
	return nr
}

func xtime(a byte) byte {
	return (a << 1) ^ ((a >> 7) * 0x1b)
}

// AES block cipher using S-box, ShiftRows, MixColumns, and AddRoundKey.
func cipher(out, in *[16]byte, rk *roundKeys, nr int) {
	k0 := &rk[0]
	s0, s1, s2, s3 := in[0]^k0[0], in[1]^k0[1], in[2]^k0[2], in[3]^k0[3]
	s4, s5, s6, s7 := in[4]^k0[4], in[5]^k0[5], in[6]^k0[6], in[7]^k0[7]
	s8, s9, s10, s11 := in[8]^k0[8], in[9]^k0[9], in[10]^k0[10], in[11]^k0[11]
	s12, s13, s14, s15 := in[12]^k0[12], in[13]^k0[13], in[14]^k0[14], in[15]^k0[15]

	for round := 1; round < nr; round++ {
		kr := &rk[round]

		// Column 0: SubBytes + ShiftRows + MixColumns + AddRoundKey
		a0, a1, a2, a3 := sbox[s0], sbox[s5], sbox[s10], sbox[s15]
		t := a0 ^ a1 ^ a2 ^ a3
		n0 := a0 ^ t ^ xtime(a0^a1) ^ kr[0]
		n1 := a1 ^ t ^ xtime(a1^a2) ^ kr[1]
		n2 := a2 ^ t ^ xtime(a2^a3) ^ kr[2]
		n3 := a3 ^ t ^ xtime(a3^a0) ^ kr[3]

		// Column 1
		a0, a1, a2, a3 = sbox[s4], sbox[s9], sbox[s14], sbox[s3]
		t = a0 ^ a1 ^ a2 ^ a3
		n4 := a0 ^ t ^ xtime(a0^a1) ^ kr[4]
		n5 := a1 ^ t ^ xtime(a1^a2) ^ kr[5]
		n6 := a2 ^ t ^ xtime(a2^a3) ^ kr[6]
		n7 := a3 ^ t ^ xtime(a3^a0) ^ kr[7]

		// Column 2
		a0, a1, a2, a3 = sbox[s8], sbox[s13], sbox[s2], sbox[s7]
		t = a0 ^ a1 ^ a2 ^ a3
		n8 := a0 ^ t ^ xtime(a0^a1) ^ kr[8]
		n9 := a1 ^ t ^ xtime(a1^a2) ^ kr[9]
		n10 := a2 ^ t ^ xtime(a2^a3) ^ kr[10]
		n11 := a3 ^ t ^ xtime(a3^a0) ^ kr[11]

		// Column 3
		a0, a1, a2, a3 = sbox[s12], sbox[s1], sbox[s6], sbox[s11]
		t = a0 ^ a1 ^ a2 ^ a3
		s12 = a0 ^ t ^ xtime(a0^a1) ^ kr[12]
		s13 = a1 ^ t ^ xtime(a1^a2) ^ kr[13]
		s14 = a2 ^ t ^ xtime(a2^a3) ^ kr[14]
		s15 = a3 ^ t ^ xtime(a3^a0) ^ kr[15]

		s0, s1, s2, s3 = n0, n1, n2, n3
		s4, s5, s6, s7 = n4, n5, n6, n7
		s8, s9, s10, s11 = n8, n9, n10, n11
	}

	// Final round: SubBytes + ShiftRows + AddRoundKey
	kf := &rk[nr]
	out[0], out[1], out[2], out[3] = sbox[s0]^kf[0], sbox[s5]^kf[1], sbox[s10]^kf[2], sbox[s15]^kf[3]
	out[4], out[5], out[6], out[7] = sbox[s4]^kf[4], sbox[s9]^kf[5], sbox[s14]^kf[6], sbox[s3]^kf[7]
	out[8], out[9], out[10], out[11] = sbox[s8]^kf[8], sbox[s13]^kf[9], sbox[s2]^kf[10], sbox[s7]^kf[11]
	out[12], out[13], out[14], out[15] = sbox[s12]^kf[12], sbox[s1]^kf[13], sbox[s6]^kf[14], sbox[s11]^kf[15]
}

func deriveKeySchedule(password []byte, nBits int, rk *roundKeys) int {
	nBytes := nBits >> 3
	var pwBuf [32]byte
	copy(pwBuf[:nBytes], password)
	var pwRK roundKeys
	nr := keyExpansion(pwBuf[:nBytes], &pwRK)
	var block, raw [16]byte
	copy(block[:], pwBuf[:16])
	cipher(&raw, &block, &pwRK, nr)

	var keyBuf [32]byte
	copy(keyBuf[:16], raw[:])
	if nBytes > 16 {
		copy(keyBuf[16:nBytes], raw[:nBytes-16])
	}
	return keyExpansion(keyBuf[:nBytes], rk)
}

func xorBlocksCtr(dst, src []byte, ctr [16]byte, rk *roundKeys, nr int) {
	n := len(src)
	fullBlocks := n >> 4
	var ks [16]byte
	for b := 0; b < fullBlocks; b++ {
		binary.BigEndian.PutUint64(ctr[8:16], uint64(b))
		cipher(&ks, &ctr, rk, nr)
		off := b * 16
		s := src[off : off+16]
		d := dst[off : off+16]
		binary.LittleEndian.PutUint64(d[0:8], binary.LittleEndian.Uint64(s[0:8])^binary.LittleEndian.Uint64(ks[0:8]))
		binary.LittleEndian.PutUint64(d[8:16], binary.LittleEndian.Uint64(s[8:16])^binary.LittleEndian.Uint64(ks[8:16]))
	}
	off := fullBlocks * 16
	if rem := n - off; rem > 0 {
		binary.BigEndian.PutUint64(ctr[8:16], uint64(fullBlocks))
		cipher(&ks, &ctr, rk, nr)
		for i := 0; i < rem; i++ {
			dst[off+i] = src[off+i] ^ ks[i]
		}
	}
}

func aesEncryptCtr(plaintext, password []byte, nBits int, nonce uint64, out []byte) []byte {
	var rk roundKeys
	nr := deriveKeySchedule(password, nBits, &rk)
	out = out[:len(plaintext)+8]

	var ctr [16]byte
	binary.LittleEndian.PutUint64(ctr[0:8], nonce)
	copy(out[0:8], ctr[0:8])

	xorBlocksCtr(out[8:], plaintext, ctr, &rk, nr)
	return out
}

func aesDecryptCtr(ciphertext, password []byte, nBits int, out []byte) []byte {
	var rk roundKeys
	nr := deriveKeySchedule(password, nBits, &rk)
	out = out[:len(ciphertext)-8]

	var ctr [16]byte
	copy(ctr[0:8], ciphertext[0:8])

	xorBlocksCtr(out, ciphertext[8:], ctr, &rk, nr)
	return out
}

const plainText = "ROMEO: But, soft! what light through yonder window breaks?\n" +
	"It is the east, and Juliet is the sun.\n" +
	"Arise, fair sun, and kill the envious moon,\n" +
	"Who is already sick and pale with grief,\n" +
	"That thou her maid art far more fair than she:\n" +
	"Be not her maid, since she is envious;\n" +
	"Her vestal livery is but sick and green\n" +
	"And none but fools do wear it; cast it off.\n" +
	"It is my lady, O, it is my love!\n" +
	"O, that she knew she were!\n" +
	"She speaks yet she says nothing: what of that?\n" +
	"Her eye discourses; I will answer it.\n" +
	"I am too bold, 'tis not to me she speaks:\n" +
	"Two of the fairest stars in all the heaven,\n" +
	"Having some business, do entreat her eyes\n" +
	"To twinkle in their spheres till they return.\n" +
	"What if her eyes were there, they in her head?\n" +
	"The brightness of her cheek would shame those stars,\n" +
	"As daylight doth a lamp; her eyes in heaven\n" +
	"Would through the airy region stream so bright\n" +
	"That birds would sing and think it were not night.\n" +
	"See, how she leans her cheek upon her hand!\n" +
	"O, that I were a glove upon that hand,\n" +
	"That I might touch that cheek!\n" +
	"JULIET: Ay me!\n" +
	"ROMEO: She speaks:\n" +
	"O, speak again, bright angel! for thou art\n" +
	"As glorious to this night, being o'er my head\n" +
	"As is a winged messenger of heaven\n" +
	"Unto the white-upturned wondering eyes\n" +
	"Of mortals that fall back to gaze on him\n" +
	"When he bestrides the lazy-pacing clouds\n" +
	"And sails upon the bosom of the air."

func xorSample(b []byte) uint32 {
	return uint32(b[8]) ^ (uint32(b[100]) << 8) ^ (uint32(b[500]) << 16) ^ (uint32(b[len(b)-1]) << 24)
}

func main() {
	var fipsPt [16]byte
	for i := 0; i < 16; i++ {
		fipsPt[i] = byte(i * 17)
	}
	var fipsKey128 [16]byte
	for i := 0; i < 16; i++ {
		fipsKey128[i] = byte(i)
	}
	var fipsKey256 [32]byte
	for i := 0; i < 32; i++ {
		fipsKey256[i] = byte(i)
	}

	var rk128, rk256 roundKeys
	var ctFips128, ctFips256 [16]byte
	nr128 := keyExpansion(fipsKey128[:], &rk128)
	nr256 := keyExpansion(fipsKey256[:], &rk256)
	cipher(&ctFips128, &fipsPt, &rk128, nr128)
	cipher(&ctFips256, &fipsPt, &rk256, nr256)
	fips128Hex := hex.EncodeToString(ctFips128[:])
	fips256Hex := hex.EncodeToString(ctFips256[:])

	plainBytes := []byte(plainText)
	passwordBytes := []byte("O Romeo, Romeo! wherefore art thou Romeo?")

	ct256Buf := make([]byte, len(plainBytes)+8)
	pt256Buf := make([]byte, len(plainBytes))
	ct128Buf := make([]byte, len(plainBytes)+8)
	pt128Buf := make([]byte, len(plainBytes))

	matched := 0
	var checksum uint32
	var firstPrefix string
	for iter := 0; iter < 400; iter++ {
		nonce := uint64(1700000000000 + iter)
		ct256 := aesEncryptCtr(plainBytes, passwordBytes, 256, nonce, ct256Buf)
		pt256 := aesDecryptCtr(ct256, passwordBytes, 256, pt256Buf)
		ct128 := aesEncryptCtr(plainBytes, passwordBytes, 128, nonce, ct128Buf)
		pt128 := aesDecryptCtr(ct128, passwordBytes, 128, pt128Buf)
		if bytes.Equal(pt256, plainBytes) && bytes.Equal(pt128, plainBytes) {
			matched++
		}
		checksum ^= xorSample(ct256) ^ xorSample(ct128)
		if iter == 0 {
			firstPrefix = hex.EncodeToString(ct256[:24])
		}
	}

	valid := fips128Hex == "69c4e0d86a7b0430d8cdb78070b4c55a" &&
		fips256Hex == "8ea2b7ca516745bfeafc49904b496089" &&
		matched == 400
	fmt.Println(fips128Hex, fips256Hex, firstPrefix, checksum, matched, valid)
}
