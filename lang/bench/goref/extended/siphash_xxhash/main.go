package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"sort"
	"strings"
)

const (
	sipC0 uint64 = 0x736f6d6570736575
	sipC1 uint64 = 0x646f72616e646f6d
	sipC2 uint64 = 0x6c7967656e657261
	sipC3 uint64 = 0x7465646279746573

	xxP1 uint64 = 0x9e3779b185ebca87
	xxP2 uint64 = 0xc2b2ae3d27d4eb4f
	xxP3 uint64 = 0x165667b19e3779f9
	xxP4 uint64 = 0x85ebca77c2b2ae63
	xxP5 uint64 = 0x27d4eb2f165667c5

	fnvOffset uint64 = 0xcbf29ce484222325
	fnvPrime  uint64 = 0x00000100000001b3

	keyStep uint64 = 0x9e3779b97f4a7c15
)

var crcTable [256]uint32

func init() {
	for i := uint32(0); i < 256; i++ {
		c := i
		for b := 0; b < 8; b++ {
			if c&1 != 0 {
				c = (c >> 1) ^ 0x82f63b78
			} else {
				c >>= 1
			}
		}
		crcTable[i] = c
	}
}

func sipHash24(k0, k1 uint64, data []byte) uint64 {
	v0 := k0 ^ sipC0
	v1 := k1 ^ sipC1
	v2 := k0 ^ sipC2
	v3 := k1 ^ sipC3

	n := len(data)
	endFull := n &^ 7
	for off := 0; off < endFull; off += 8 {
		m := binary.LittleEndian.Uint64(data[off:])
		v3 ^= m
		for r := 0; r < 2; r++ {
			v0 += v1
			v1 = bits.RotateLeft64(v1, 13) ^ v0
			v0 = bits.RotateLeft64(v0, 32)
			v2 += v3
			v3 = bits.RotateLeft64(v3, 16) ^ v2
			v0 += v3
			v3 = bits.RotateLeft64(v3, 21) ^ v0
			v2 += v1
			v1 = bits.RotateLeft64(v1, 17) ^ v2
			v2 = bits.RotateLeft64(v2, 32)
		}
		v0 ^= m
	}

	b := uint64(n&0xff) << 56
	for off, shift := endFull, uint(0); off < n; off, shift = off+1, shift+8 {
		b |= uint64(data[off]) << shift
	}
	v3 ^= b
	for r := 0; r < 2; r++ {
		v0 += v1
		v1 = bits.RotateLeft64(v1, 13) ^ v0
		v0 = bits.RotateLeft64(v0, 32)
		v2 += v3
		v3 = bits.RotateLeft64(v3, 16) ^ v2
		v0 += v3
		v3 = bits.RotateLeft64(v3, 21) ^ v0
		v2 += v1
		v1 = bits.RotateLeft64(v1, 17) ^ v2
		v2 = bits.RotateLeft64(v2, 32)
	}
	v0 ^= b

	v2 ^= 0xff
	for r := 0; r < 4; r++ {
		v0 += v1
		v1 = bits.RotateLeft64(v1, 13) ^ v0
		v0 = bits.RotateLeft64(v0, 32)
		v2 += v3
		v3 = bits.RotateLeft64(v3, 16) ^ v2
		v0 += v3
		v3 = bits.RotateLeft64(v3, 21) ^ v0
		v2 += v1
		v1 = bits.RotateLeft64(v1, 17) ^ v2
		v2 = bits.RotateLeft64(v2, 32)
	}
	return v0 ^ v1 ^ v2 ^ v3
}

func xxRound(acc, inp uint64) uint64 {
	return bits.RotateLeft64(acc+inp*xxP2, 31) * xxP1
}

func xxMerge(acc, val uint64) uint64 {
	return (acc^xxRound(0, val))*xxP1 + xxP4
}

func xxHash64(data []byte, seed uint64) uint64 {
	n := len(data)
	var h uint64
	off := 0

	if n >= 32 {
		v1 := seed + xxP1 + xxP2
		v2 := seed + xxP2
		v3 := seed
		v4 := seed - xxP1
		limit := n - 32
		for off <= limit {
			p := data[off : off+32]
			_ = p[31]
			v1 = xxRound(v1, binary.LittleEndian.Uint64(p[0:8]))
			v2 = xxRound(v2, binary.LittleEndian.Uint64(p[8:16]))
			v3 = xxRound(v3, binary.LittleEndian.Uint64(p[16:24]))
			v4 = xxRound(v4, binary.LittleEndian.Uint64(p[24:32]))
			off += 32
		}
		h = bits.RotateLeft64(v1, 1) + bits.RotateLeft64(v2, 7) + bits.RotateLeft64(v3, 12) + bits.RotateLeft64(v4, 18)
		h = xxMerge(h, v1)
		h = xxMerge(h, v2)
		h = xxMerge(h, v3)
		h = xxMerge(h, v4)
	} else {
		h = seed + xxP5
	}

	h += uint64(n)

	for off+8 <= n {
		k1 := xxRound(0, binary.LittleEndian.Uint64(data[off:]))
		h = bits.RotateLeft64(h^k1, 27)*xxP1 + xxP4
		off += 8
	}
	if off+4 <= n {
		h = bits.RotateLeft64(h^uint64(binary.LittleEndian.Uint32(data[off:]))*xxP1, 23)*xxP2 + xxP3
		off += 4
	}
	for off < n {
		h = bits.RotateLeft64(h^uint64(data[off])*xxP5, 11) * xxP1
		off++
	}

	h ^= h >> 33
	h *= xxP2
	h ^= h >> 29
	h *= xxP3
	h ^= h >> 32
	return h
}

func murmur3_32(data []byte, seed uint32) uint32 {
	n := len(data)
	endFull := n &^ 3
	h := seed
	for off := 0; off < endFull; off += 4 {
		k := binary.LittleEndian.Uint32(data[off:])
		k *= 0xcc9e2d51
		k = bits.RotateLeft32(k, 15)
		k *= 0x1b873593
		h ^= k
		h = bits.RotateLeft32(h, 13)*5 + 0xe6546b64
	}
	if endFull < n {
		var k1 uint32
		for off, shift := endFull, uint(0); off < n; off, shift = off+1, shift+8 {
			k1 |= uint32(data[off]) << shift
		}
		k1 *= 0xcc9e2d51
		k1 = bits.RotateLeft32(k1, 15)
		k1 *= 0x1b873593
		h ^= k1
	}
	h ^= uint32(n)
	h ^= h >> 16
	h *= 0x85ebca6b
	h ^= h >> 13
	h *= 0xc2b2ae35
	h ^= h >> 16
	return h
}

func crc32c(data []byte) uint32 {
	crc := uint32(0xffffffff)
	for _, b := range data {
		crc = crcTable[(crc^uint32(b))&0xff] ^ (crc >> 8)
	}
	return ^crc
}

func fnv1a64(data []byte) uint64 {
	h := fnvOffset
	for _, b := range data {
		h = (h ^ uint64(b)) * fnvPrime
	}
	return h
}

func hashPayload(sessionK0, sessionK1 uint64, payload []byte, idx int) ([32]byte, uint64, uint64, uint32, uint32, uint64) {
	idxU64 := uint64(idx)
	pk0 := sessionK0 ^ (idxU64 * keyStep)
	pk1 := sessionK1 + idxU64
	sip := sipHash24(pk0, pk1, payload)
	xxh := xxHash64(payload, idxU64)
	mm3 := murmur3_32(payload, uint32(idx))
	crc := crc32c(payload)
	fnv := fnv1a64(payload)
	var leaf [32]byte
	binary.BigEndian.PutUint64(leaf[0:8], sip)
	binary.BigEndian.PutUint64(leaf[8:16], xxh)
	binary.BigEndian.PutUint32(leaf[16:20], mm3)
	binary.BigEndian.PutUint32(leaf[20:24], crc)
	binary.BigEndian.PutUint64(leaf[24:32], fnv)
	return leaf, sip, xxh, mm3, crc, fnv
}

func main() {
	rawMaster := []byte("typestrict-multihash-master-key-2026")
	sessionK0 := fnv1a64(rawMaster) ^ 0x13579bdf2468ace0
	sessionK1 := xxHash64(rawMaster, 0x9e3779b97f4a7c15) ^ 0xfedcba9876543210

	var sipMsg [15]byte
	for i := 0; i < 15; i++ {
		sipMsg[i] = byte(i)
	}
	vectorsOk := sipHash24(0x0706050403020100, 0x0f0e0d0c0b0a0908, sipMsg[:]) == 0xa129ca6149be45e5 &&
		xxHash64([]byte("abc"), 0) == 0x44bc2cf5ad770999 &&
		murmur3_32([]byte("abc"), 0) == 0xb3dd93fa &&
		crc32c([]byte("123456789")) == 0xe3069283 &&
		fnv1a64([]byte("foobar")) == 0x85944171f73967e8

	const corpusLen = 16384
	var corpus [corpusLen]byte
	for i := 0; i < corpusLen; i++ {
		corpus[i] = byte((i*73 + (i/13)*29 + 17) & 0xff)
	}

	stats := map[string]int{}
	nodes := make([][32]byte, 6000)
	for i := 0; i < 6000; i++ {
		l := 768 + (i*389)%1792
		if i%10 == 0 {
			l = 8 + (i % 23)
		}
		off := (i*53 + (i%7)*13) % 13000
		leaf, sip, xxh, mm3, crc, fnv := hashPayload(sessionK0, sessionK1, corpus[off:off+l], i)
		nodes[i] = leaf
		stats["payloads"]++
		if l >= 32 {
			stats["striped_xxh"]++
		}
		if sip&1 == 1 {
			stats["sip_odd"]++
		}
		if xxh&1 == 1 {
			stats["xxh_odd"]++
		}
		if mm3&1 == 1 {
			stats["mm3_odd"]++
		}
		if crc&1 == 1 {
			stats["crc_odd"]++
		}
		if fnv&1 == 1 {
			stats["fnv_odd"]++
		}
	}

	level := 0
	var pair [64]byte
	for len(nodes) > 1 {
		next := make([][32]byte, 0, (len(nodes)+1)/2)
		for i := 0; i < len(nodes); i += 2 {
			copy(pair[0:32], nodes[i][:])
			if i+1 < len(nodes) {
				copy(pair[32:64], nodes[i+1][:])
			} else {
				copy(pair[32:64], nodes[i][:])
			}
			parent, _, _, _, _, _ := hashPayload(sessionK0, sessionK1, pair[:], level*100000+i)
			next = append(next, parent)
		}
		nodes = next
		level++
	}
	stats["merkle_levels"] = level

	keys := make([]string, 0, len(stats))
	for k := range stats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s=%d", k, stats[k])
	}

	fmt.Println(hex.EncodeToString(nodes[0][:]), vectorsOk, strings.Join(parts, ","))
}
