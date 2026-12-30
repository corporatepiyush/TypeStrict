package main

import (
	"bytes"
	"fmt"
)

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

var decodeTable [256]byte

func init() {
	for i := range decodeTable {
		decodeTable[i] = 63
	}
	for c := 'A'; c <= 'Z'; c++ {
		decodeTable[c] = byte(c - 'A')
	}
	for c := 'a'; c <= 'z'; c++ {
		decodeTable[c] = byte(c - 'a' + 26)
	}
	for c := '0'; c <= '9'; c++ {
		decodeTable[c] = byte(c - '0' + 52)
	}
	decodeTable['+'] = 62
	decodeTable['/'] = 63
}

func encode(dst, src []byte) {
	for len(src) >= 3 && len(dst) >= 4 {
		n := uint32(src[0])<<16 | uint32(src[1])<<8 | uint32(src[2])
		dst[0] = alphabet[(n>>18)&63]
		dst[1] = alphabet[(n>>12)&63]
		dst[2] = alphabet[(n>>6)&63]
		dst[3] = alphabet[n&63]
		src = src[3:]
		dst = dst[4:]
	}
}

func decode(dst, src []byte) {
	tbl := &decodeTable
	for len(src) >= 4 && len(dst) >= 3 {
		n := uint32(tbl[src[0]])<<18 | uint32(tbl[src[1]])<<12 | uint32(tbl[src[2]])<<6 | uint32(tbl[src[3]])
		dst[0] = byte(n >> 16)
		dst[1] = byte(n >> 8)
		dst[2] = byte(n)
		src = src[4:]
		dst = dst[3:]
	}
}

func main() {
	const dataLen = 300000
	data := make([]byte, dataLen)
	for i := range data {
		data[i] = byte(i*31 + 7)
	}

	text := make([]byte, (dataLen/3)*4)
	back := make([]byte, dataLen)

	total := 0
	for n := 20; ; n-- {
		encode(text, data)
		decode(back, text)
		if n <= 0 {
			break
		}
		if bytes.Equal(back, data) {
			total += len(back)
		}
	}

	fmt.Printf("%d %d %s\n", total, len(text), string(text[:16]))
}
