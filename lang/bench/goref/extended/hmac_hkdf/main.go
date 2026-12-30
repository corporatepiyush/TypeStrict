package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

var (
	ipadBlock  [64]byte
	opadBlock  [64]byte
	zeroSalt32 [32]byte
)

func init() {
	for i := 0; i < 64; i++ {
		ipadBlock[i] = 0x36
		opadBlock[i] = 0x5c
	}
}

func rfc2104HmacSha256(key, data []byte) [32]byte {
	var kBlock [64]byte
	if len(key) > 64 {
		sum := sha256.Sum256(key)
		copy(kBlock[:], sum[:])
	} else {
		copy(kBlock[:], key)
	}
	var innerKey, outerKey [64]byte
	for i := 0; i < 64; i++ {
		innerKey[i] = kBlock[i] ^ ipadBlock[i]
		outerKey[i] = kBlock[i] ^ opadBlock[i]
	}

	hi := sha256.New()
	hi.Write(innerKey[:])
	hi.Write(data)
	var innerSum [32]byte
	hi.Sum(innerSum[:0])

	ho := sha256.New()
	ho.Write(outerKey[:])
	ho.Write(innerSum[:])
	var out [32]byte
	ho.Sum(out[:0])
	return out
}

func stdHmacSha256(key, data []byte) [32]byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	var out [32]byte
	mac.Sum(out[:0])
	return out
}

func hkdfExtract(salt, ikm []byte) [32]byte {
	if len(salt) == 0 {
		return rfc2104HmacSha256(zeroSalt32[:], ikm)
	}
	return rfc2104HmacSha256(salt, ikm)
}

func hkdfExpand(prk, info []byte, okmLen int) []byte {
	blocks := (okmLen + 31) / 32
	out := make([]byte, 0, blocks*32)
	var prev []byte
	var ctr [1]byte
	mac := hmac.New(sha256.New, prk)
	var block [32]byte
	for i := 1; i <= blocks; i++ {
		mac.Reset()
		if len(prev) > 0 {
			mac.Write(prev)
		}
		mac.Write(info)
		ctr[0] = byte(i)
		mac.Write(ctr[:])
		mac.Sum(block[:0])
		out = append(out, block[:]...)
		prev = out[len(out)-32:]
	}
	return out[:okmLen]
}

func hashLeaf(subkey []byte) [32]byte {
	var buf [33]byte
	buf[0] = 0x00
	copy(buf[1:], subkey)
	return sha256.Sum256(buf[:])
}

func hashPair(left, right [32]byte) [32]byte {
	var buf [65]byte
	buf[0] = 0x01
	copy(buf[1:33], left[:])
	copy(buf[33:65], right[:])
	return sha256.Sum256(buf[:])
}

type proofStep struct {
	sibling [32]byte
	isRight bool
}

func buildTreeLevels(leaves [][32]byte) [][][32]byte {
	levels := [][][32]byte{leaves}
	cur := leaves
	for len(cur) > 1 {
		next := make([][32]byte, len(cur)/2)
		for i := 0; i < len(cur); i += 2 {
			next[i/2] = hashPair(cur[i], cur[i+1])
		}
		levels = append(levels, next)
		cur = next
	}
	return levels
}

func generateProof(levels [][][32]byte, leafIdx int, dst *[11]proofStep) {
	idx := leafIdx
	for lvl := 0; lvl < len(levels)-1; lvl++ {
		isRight := idx%2 == 0
		sibIdx := idx - 1
		if isRight {
			sibIdx = idx + 1
		}
		dst[lvl] = proofStep{sibling: levels[lvl][sibIdx], isRight: isRight}
		idx /= 2
	}
}

func verifyProof(leaf [32]byte, proof []proofStep, root [32]byte) bool {
	cur := leaf
	for _, step := range proof {
		if step.isRight {
			cur = hashPair(cur, step.sibling)
		} else {
			cur = hashPair(step.sibling, cur)
		}
	}
	return cur == root
}

const (
	expectedTc1Prk = "077709362c2e32df0ddc3f0dc47bba6390b6c73bb50f9c3122ec844ad7c2b3e5"
	expectedTc1Okm = "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865"
)

func main() {
	tc1Ikm := bytes.Repeat([]byte{0x0b}, 22)
	tc1Salt := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c}
	tc1Info := []byte{0xf0, 0xf1, 0xf2, 0xf3, 0xf4, 0xf5, 0xf6, 0xf7, 0xf8, 0xf9}

	tc1Prk := hkdfExtract(tc1Salt, tc1Ikm)
	hmacParity := tc1Prk == stdHmacSha256(tc1Salt, tc1Ikm)
	tc1Okm := hkdfExpand(tc1Prk[:], tc1Info, 42)

	master := []byte("typestrict-hkdf-merkle-root-secret-2026")
	salt := []byte("typestrict-rfc5869-salt-v1")
	domain := []byte("subkey-v1:")
	prk := hkdfExtract(salt, master)

	leafHashes := make([][32]byte, 2048)
	var xorFold [32]byte
	infoBuf := make([]byte, len(domain)+4)
	copy(infoBuf, domain)

	for i := 0; i < 4000; i++ {
		binary.BigEndian.PutUint32(infoBuf[len(domain):], uint32(i))
		okm := hkdfExpand(prk[:], infoBuf, 128)
		tag := rfc2104HmacSha256(okm[0:32], okm[32:128])
		if i < 2048 {
			leafHashes[i] = hashLeaf(tag[:])
		}
		for b := 0; b < 32; b++ {
			xorFold[b] ^= tag[b]
		}
	}

	levels := buildTreeLevels(leafHashes)
	root := levels[len(levels)-1][0]

	verified := 0
	var proofBuf [11]proofStep
	for i := 0; i < 24000; i++ {
		leafIdx := (i*131 + 17) % 2048
		generateProof(levels, leafIdx, &proofBuf)
		if verifyProof(leafHashes[leafIdx], proofBuf[:], root) {
			verified++
		}
	}

	generateProof(levels, 42, &proofBuf)
	tamperedRejected := !verifyProof(leafHashes[43], proofBuf[:], root)

	prkHex := hex.EncodeToString(tc1Prk[:])
	okmHex := hex.EncodeToString(tc1Okm)
	valid := hmacParity &&
		prkHex == expectedTc1Prk &&
		okmHex == expectedTc1Okm &&
		verified == 24000 &&
		tamperedRejected

	fmt.Printf("%s %s %s %s %d %t\n", prkHex, okmHex, hex.EncodeToString(root[:]), hex.EncodeToString(xorFold[:]), verified, valid)
}
