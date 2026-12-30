package main

import (
	"fmt"
	"math"
	"math/bits"
	"strings"
)

const (
	lcgMul    = 1103515245
	lcgAdd    = 12345
	lcgMask   = 2147483647
	hllP      = 12
	registers = 1 << hllP
)

func nextSeed(s int64) int64 {
	return (s*lcgMul + lcgAdd) & lcgMask
}

func pick(s, r int64) int64 {
	return (s >> 8) % r
}

func hash64(value, seed int64) uint64 {
	const (
		a uint64 = 0x9e3779b97f4a7c15
		b uint64 = 0xbf58476d1ce4e5b9
		c uint64 = 0x94d049bb133111eb
	)
	z := uint64(value) + (uint64(seed)+1)*a
	z = (z ^ (z >> 30)) * b
	z = (z ^ (z >> 27)) * c
	return z ^ (z >> 31)
}

var pow2Neg [64]float64

func init() {
	for i := range pow2Neg {
		pow2Neg[i] = math.Ldexp(1.0, -i)
	}
}

type HLL struct {
	regs [registers]uint8
}

func (h *HLL) Add(x int64) {
	v := hash64(x, 5)
	at := v >> (64 - hllP)
	// Count leading zeros in the lower 52 bits (sentinel 1 at bit 11 stops at 52).
	rank := uint8(bits.LeadingZeros64((v<<hllP)|(1<<(hllP-1))) + 1)
	if rank > h.regs[at] {
		h.regs[at] = rank
	}
}

func (h *HLL) Estimate() float64 {
	const m = float64(registers)
	const alphaMM = (0.7213 / (1.0 + 1.079/m)) * m * m
	var total float64
	empty := 0
	for _, r := range h.regs {
		total += pow2Neg[r]
		if r == 0 {
			empty++
		}
	}
	raw := alphaMM / total
	if raw < 2.5*m && empty > 0 {
		return m * math.Log(m/float64(empty))
	}
	return raw
}

func (h *HLL) Close(exact int) bool {
	ef := float64(exact)
	return math.Abs(h.Estimate()-ef) < 0.05*ef
}

func main() {
	var sketch HLL
	seen := make(map[int64]struct{})
	var seed int64 = 47
	var report strings.Builder

	for i := 0; i < 200000; i++ {
		s1 := nextSeed(seed)
		s2 := nextSeed(s1)
		x := pick(s1, 60000) + pick(s2, 3)*100000
		seed = s2
		seen[x] = struct{}{}
		sketch.Add(x)
		if i%50000 == 49999 {
			if report.Len() > 0 {
				report.WriteByte(' ')
			}
			n := len(seen)
			fmt.Fprintf(&report, "%d:%t", n, sketch.Close(n))
		}
	}
	fmt.Println(report.String())
}
