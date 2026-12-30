package main

import (
	"fmt"
	"slices"
)

const (
	ringSize   = int64(1073741824)
	numPoints  = 160
	numServers = 10
	numKeys    = 100000
)

func mix(h, v int64) int64 {
	return (h*131 + v) % 1000000007
}

func scramble(x int64) int64 {
	a := x * (-7046029254386353131)
	return (a ^ (a >> 29)) & (ringSize - 1)
}

type ringEntry struct {
	pos    int64
	server int64
}

type hashRing struct {
	entries []ringEntry
}

func (r *hashRing) addServer(server int64) {
	for i := int64(0); i < numPoints; i++ {
		p := scramble(server*1000003 + i)
		r.entries = append(r.entries, ringEntry{pos: p, server: server})
	}
}

func (r *hashRing) finalize() {
	slices.SortStableFunc(r.entries, func(a, b ringEntry) int {
		if a.pos < b.pos {
			return -1
		}
		if a.pos > b.pos {
			return 1
		}
		return 0
	})
	if len(r.entries) == 0 {
		return
	}
	w := 0
	for i := 1; i < len(r.entries); i++ {
		if r.entries[i].pos == r.entries[w].pos {
			// Last write wins, matching Dict.set semantics.
			r.entries[w].server = r.entries[i].server
		} else {
			w++
			r.entries[w] = r.entries[i]
		}
	}
	r.entries = r.entries[:w+1]
}

func (r *hashRing) removeServer(server int64) {
	toRemove := make(map[int64]struct{}, numPoints)
	for i := int64(0); i < numPoints; i++ {
		toRemove[scramble(server*1000003+i)] = struct{}{}
	}
	w := 0
	for _, e := range r.entries {
		if _, drop := toRemove[e.pos]; !drop {
			r.entries[w] = e
			w++
		}
	}
	r.entries = r.entries[:w]
}

func (r *hashRing) owner(key int64) int64 {
	p := scramble(key + 77)
	lo, hi := 0, len(r.entries)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if r.entries[mid].pos < p {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(r.entries) {
		return r.entries[lo].server
	}
	return r.entries[0].server
}

func main() {
	r := hashRing{entries: make([]ringEntry, 0, numServers*numPoints)}
	for s := int64(0); s < numServers; s++ {
		r.addServer(s)
	}
	r.finalize()
	tenSize := len(r.entries)

	before := make([]int64, numKeys)
	var loads [numServers]int
	var hash int64
	for k := int64(0); k < numKeys; k++ {
		o := r.owner(k)
		before[k] = o
		loads[o]++
		hash = mix(hash, o)
	}

	r.removeServer(3)

	moved := 0
	wrong := 0
	for k := int64(0); k < numKeys; k++ {
		after := r.owner(k)
		if before[k] != after {
			moved++
			if before[k] != 3 {
				wrong++
			}
		}
	}

	minLoad := numKeys
	for _, n := range loads {
		if n < minLoad {
			minLoad = n
		}
	}
	fmt.Printf("%d moved=%d wrong=%d hash=%d least=%t\n", tenSize, moved, wrong, hash, minLoad > 5000)
}
