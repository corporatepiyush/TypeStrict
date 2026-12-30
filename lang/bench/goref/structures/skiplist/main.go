package main

import "fmt"

const (
	lcgMul  = 1103515245
	lcgAdd  = 12345
	lcgMod  = 1<<31 - 1
	mixMod  = 1000000007
	levels  = 12
	room    = 5200
	noneIdx = int32(-1)
)

var emptyNext = [levels]int32{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1}

type skipNode struct {
	key  int
	next [levels]int32
}

type skipList struct {
	nodes [room]skipNode
	used  int32
	free  []int32
}

func newSkipList() *skipList {
	s := &skipList{
		used: 1,
		free: make([]int32, 0, 256),
	}
	s.nodes[0].next = emptyNext
	return s
}

func height(key int) int {
	bits := (int64(key+1) * 2654435761) >> 16
	h := 1
	for (bits&3) == 0 && h < levels {
		bits >>= 2
		h++
	}
	return h
}

func (s *skipList) predecessors(key int, preds *[levels]int32) {
	cur := int32(0)
	for lvl := levels - 1; lvl >= 0; lvl-- {
		for {
			after := s.nodes[cur].next[lvl]
			if after == noneIdx || s.nodes[after].key >= key {
				break
			}
			cur = after
		}
		preds[lvl] = cur
	}
}

func (s *skipList) has(key int) bool {
	cur := int32(0)
	for lvl := levels - 1; lvl >= 0; lvl-- {
		for {
			after := s.nodes[cur].next[lvl]
			if after == noneIdx || s.nodes[after].key >= key {
				break
			}
			cur = after
		}
	}
	after := s.nodes[cur].next[0]
	return after != noneIdx && s.nodes[after].key == key
}

func (s *skipList) insert(key int) {
	var preds [levels]int32
	s.predecessors(key, &preds)
	after := s.nodes[preds[0]].next[0]
	if after != noneIdx && s.nodes[after].key == key {
		return
	}
	var nd int32
	if nf := len(s.free); nf > 0 {
		nd = s.free[nf-1]
		s.free = s.free[:nf-1]
	} else {
		nd = s.used
		s.used++
	}
	h := height(key)
	s.nodes[nd].key = key
	s.nodes[nd].next = emptyNext
	for lvl := 0; lvl < h; lvl++ {
		p := preds[lvl]
		s.nodes[nd].next[lvl] = s.nodes[p].next[lvl]
		s.nodes[p].next[lvl] = nd
	}
}

func (s *skipList) remove(key int) {
	var preds [levels]int32
	s.predecessors(key, &preds)
	after := s.nodes[preds[0]].next[0]
	if after == noneIdx || s.nodes[after].key != key {
		return
	}
	for lvl := 0; lvl < levels; lvl++ {
		p := preds[lvl]
		if s.nodes[p].next[lvl] != after {
			break
		}
		s.nodes[p].next[lvl] = s.nodes[after].next[lvl]
	}
	s.free = append(s.free, after)
}

func (s *skipList) ordered(lvl int) bool {
	last := -1
	cur := int32(0)
	for {
		after := s.nodes[cur].next[lvl]
		if after == noneIdx {
			return true
		}
		k := s.nodes[after].key
		if last >= k || lvl >= height(k) {
			return false
		}
		last = k
		cur = after
	}
}

func runSteps(s *skipList, seed int64, n int) int64 {
	for i := 0; i < n; i++ {
		seed = (seed*lcgMul + lcgAdd) & lcgMod
		key := int((seed >> 8) % 5003)
		if (seed>>3)%3 == 0 {
			s.remove(key)
		} else {
			s.insert(key)
		}
	}
	return seed
}

func report(s *skipList, buf []int) string {
	all := buf[:0]
	for cur := s.nodes[0].next[0]; cur != noneIdx; cur = s.nodes[cur].next[0] {
		all = append(all, s.nodes[cur].key)
	}
	var hash int64
	for _, k := range all {
		hash = (hash*131 + int64(k)) % mixMod
	}
	minKey, maxKey := -1, -1
	if len(all) > 0 {
		minKey = all[0]
		maxKey = all[len(all)-1]
	}
	hits := 0
	for k := 0; k < 5003; k += 7 {
		if s.has(k) {
			hits++
		}
	}
	sound := true
	for lvl := 0; lvl < levels; lvl++ {
		if !s.ordered(lvl) {
			sound = false
			break
		}
	}
	return fmt.Sprintf("size=%d hash=%d min=%d max=%d hits=%d sound=%t", len(all), hash, minKey, maxKey, hits, sound)
}

func main() {
	s := newSkipList()
	buf := make([]int, 0, 5003)
	seed := runSteps(s, 1, 30000)
	first := report(s, buf)
	runSteps(s, seed, 30000)
	second := report(s, buf)
	fmt.Printf("%s\n%s\n", first, second)
}
