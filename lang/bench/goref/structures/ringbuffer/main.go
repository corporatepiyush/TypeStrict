package main

import "fmt"

const (
	lcgMul   = 1103515245
	lcgAdd   = 12345
	lcgMod   = 1<<31 - 1
	mixMod   = 1000000007
	ringSize = 1024
	ringMask = ringSize - 1
)

func nextSeed(seed int64) int64 {
	return (seed*lcgMul + lcgAdd) & lcgMod
}

func pick(seed int64, r int) int {
	return int((seed >> 8) % int64(r))
}

func mix(h, v int64) int64 {
	return (h*131 + v) % mixMod
}

type ringBuffer struct {
	slots   [ringSize]int
	written int
	total   int
}

func (r *ringBuffer) write(x int) {
	at := r.written & ringMask
	old := 0
	if r.written >= ringSize {
		old = r.slots[at]
	}
	r.slots[at] = x
	r.written++
	r.total += x - old
}

func main() {
	var r ringBuffer
	var seed int64 = 4
	var seen int64
	for i := 0; i < 1000000; i++ {
		seed = nextSeed(seed)
		r.write(pick(seed, 1000))
		seen = mix(seen, int64(r.total))
	}
	fmt.Printf("%d %d %d\n", r.written, r.total, seen)
}
