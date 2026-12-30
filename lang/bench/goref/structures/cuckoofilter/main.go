package main

import "fmt"

const (
	numBuckets  = 32768
	bucketSlots = 4
	totalSlots  = numBuckets * bucketSlots
	maxKicks    = 500
	numInsert   = 100000
	numForget   = 50000
)

func splitmixHash(value, seed int64) uint64 {
	const (
		a = uint64(0x9e3779b97f4a7c15)
		b = uint64(0xbf58476d1ce4e5b9)
		c = uint64(0x94d049bb133111eb)
	)
	z := uint64(value) + (uint64(seed)+1)*a
	z = (z ^ (z >> 30)) * b
	z = (z ^ (z >> 27)) * c
	return z ^ (z >> 31)
}

func fingerprint(x int64) uint16 {
	fp := uint16((splitmixHash(x, 1) >> 40) & 65535)
	if fp == 0 {
		return 1
	}
	return fp
}

func firstBucket(x int64) int {
	return int((splitmixHash(x, 2) >> 30) & (numBuckets - 1))
}

func otherBucket(bucket int, fp uint16) int {
	return bucket ^ int((splitmixHash(int64(fp), 3)>>30)&(numBuckets-1))
}

type cuckooFilter [totalSlots]uint16

func (f *cuckooFilter) findInBucket(bucket int, value uint16) int {
	base := bucket * bucketSlots
	if f[base] == value {
		return base
	}
	if f[base+1] == value {
		return base + 1
	}
	if f[base+2] == value {
		return base + 2
	}
	if f[base+3] == value {
		return base + 3
	}
	return -1
}

func (f *cuckooFilter) insert(x int64) bool {
	fp := fingerprint(x)
	a := firstBucket(x)
	if free := f.findInBucket(a, 0); free >= 0 {
		f[free] = fp
		return true
	}
	bucket := otherBucket(a, fp)
	for kicks := 0; ; kicks++ {
		if free := f.findInBucket(bucket, 0); free >= 0 {
			f[free] = fp
			return true
		}
		if kicks > maxKicks {
			return false
		}
		victim := bucket*bucketSlots + (kicks & 3)
		evicted := f[victim]
		f[victim] = fp
		bucket = otherBucket(bucket, evicted)
		fp = evicted
	}
}

func (f *cuckooFilter) contains(x int64) bool {
	fp := fingerprint(x)
	a := firstBucket(x)
	return f.findInBucket(a, fp) >= 0 || f.findInBucket(otherBucket(a, fp), fp) >= 0
}

func (f *cuckooFilter) remove(x int64) {
	fp := fingerprint(x)
	a := firstBucket(x)
	if at := f.findInBucket(a, fp); at >= 0 {
		f[at] = 0
		return
	}
	if at := f.findInBucket(otherBucket(a, fp), fp); at >= 0 {
		f[at] = 0
	}
}

func main() {
	var f cuckooFilter
	lost := 0
	for i := int64(0); i < numInsert; i++ {
		if !f.insert(i) {
			lost++
		}
	}
	missed := 0
	for i := int64(0); i < numInsert; i++ {
		if !f.contains(i) {
			missed++
		}
	}
	wrong := 0
	for i := int64(0); i < numInsert; i++ {
		if f.contains(i + 1000000) {
			wrong++
		}
	}
	for i := int64(0); i < numForget; i++ {
		f.remove(i)
	}
	stillThere := 0
	for i := int64(numForget); i < numInsert; i++ {
		if !f.contains(i) {
			stillThere++
		}
	}
	ghosts := 0
	for i := int64(0); i < numForget; i++ {
		if f.contains(i) {
			ghosts++
		}
	}
	fmt.Printf("lost=%d missed=%d wrong_small=%t kept=%d ghosts_small=%t\n", lost, missed, wrong < 100, stillThere, ghosts < 50)
}
