package main

import (
	"fmt"
	"os"
)

const (
	btDegree  = 16
	btMaxKeys = 2*btDegree - 1
	btMinKeys = btDegree - 1
	btMaxKids = 2 * btDegree
)

type btNode struct {
	leaf bool
	n    int
	keys [btMaxKeys]int64
	kids [btMaxKids]*btNode
}

func (n *btNode) find(k int64) (int, bool) {
	lo, hi := 0, n.n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if n.keys[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo, lo < n.n && n.keys[lo] == k
}

type sortedSet struct {
	root *btNode
	size int
}

func (s *sortedSet) has(k int64) bool {
	x := s.root
	for x != nil {
		i, found := x.find(k)
		if found {
			return true
		}
		if x.leaf {
			return false
		}
		x = x.kids[i]
	}
	return false
}

func splitChild(parent *btNode, i int) {
	y := parent.kids[i]
	z := &btNode{leaf: y.leaf, n: btMinKeys}
	copy(z.keys[:btMinKeys], y.keys[btDegree:btMaxKeys])
	if !y.leaf {
		copy(z.kids[:btDegree], y.kids[btDegree:btMaxKids])
		clear(y.kids[btDegree:btMaxKids])
	}
	med := y.keys[btMinKeys]
	y.n = btMinKeys

	copy(parent.kids[i+2:parent.n+2], parent.kids[i+1:parent.n+1])
	parent.kids[i+1] = z
	copy(parent.keys[i+1:parent.n+1], parent.keys[i:parent.n])
	parent.keys[i] = med
	parent.n++
}

func (s *sortedSet) insert(k int64) {
	if s.root == nil {
		r := &btNode{leaf: true, n: 1}
		r.keys[0] = k
		s.root = r
		s.size = 1
		return
	}
	if s.root.n == btMaxKeys {
		nr := &btNode{leaf: false}
		nr.kids[0] = s.root
		splitChild(nr, 0)
		s.root = nr
	}
	x := s.root
	for {
		i, found := x.find(k)
		if found {
			return
		}
		if x.leaf {
			copy(x.keys[i+1:x.n+1], x.keys[i:x.n])
			x.keys[i] = k
			x.n++
			s.size++
			return
		}
		if x.kids[i].n == btMaxKeys {
			splitChild(x, i)
			if k == x.keys[i] {
				return
			}
			if k > x.keys[i] {
				i++
			}
		}
		x = x.kids[i]
	}
}

func borrowFromPrev(x *btNode, i int) {
	child := x.kids[i]
	sib := x.kids[i-1]
	copy(child.keys[1:child.n+1], child.keys[:child.n])
	if !child.leaf {
		copy(child.kids[1:child.n+2], child.kids[:child.n+1])
		child.kids[0] = sib.kids[sib.n]
		sib.kids[sib.n] = nil
	}
	child.keys[0] = x.keys[i-1]
	x.keys[i-1] = sib.keys[sib.n-1]
	child.n++
	sib.n--
}

func borrowFromNext(x *btNode, i int) {
	child := x.kids[i]
	sib := x.kids[i+1]
	child.keys[child.n] = x.keys[i]
	if !child.leaf {
		child.kids[child.n+1] = sib.kids[0]
	}
	x.keys[i] = sib.keys[0]
	copy(sib.keys[:sib.n-1], sib.keys[1:sib.n])
	if !sib.leaf {
		copy(sib.kids[:sib.n], sib.kids[1:sib.n+1])
		sib.kids[sib.n] = nil
	}
	child.n++
	sib.n--
}

func mergeKids(x *btNode, i int) {
	left := x.kids[i]
	right := x.kids[i+1]
	left.keys[left.n] = x.keys[i]
	copy(left.keys[left.n+1:], right.keys[:right.n])
	if !left.leaf {
		copy(left.kids[left.n+1:], right.kids[:right.n+1])
	}
	left.n += 1 + right.n

	copy(x.keys[i:x.n-1], x.keys[i+1:x.n])
	copy(x.kids[i+1:x.n], x.kids[i+2:x.n+1])
	x.kids[x.n] = nil
	x.n--
}

func deleteFrom(x *btNode, k int64) bool {
	for {
		i, found := x.find(k)
		if found {
			if x.leaf {
				copy(x.keys[i:x.n-1], x.keys[i+1:x.n])
				x.n--
				return true
			}
			if x.kids[i].n >= btDegree {
				c := x.kids[i]
				for !c.leaf {
					c = c.kids[c.n]
				}
				pred := c.keys[c.n-1]
				x.keys[i] = pred
				x = x.kids[i]
				k = pred
				continue
			}
			if x.kids[i+1].n >= btDegree {
				c := x.kids[i+1]
				for !c.leaf {
					c = c.kids[0]
				}
				succ := c.keys[0]
				x.keys[i] = succ
				x = x.kids[i+1]
				k = succ
				continue
			}
			mergeKids(x, i)
			x = x.kids[i]
			continue
		}
		if x.leaf {
			return false
		}
		if x.kids[i].n == btMinKeys {
			if i > 0 && x.kids[i-1].n >= btDegree {
				borrowFromPrev(x, i)
			} else if i < x.n && x.kids[i+1].n >= btDegree {
				borrowFromNext(x, i)
			} else {
				if i < x.n {
					mergeKids(x, i)
				} else {
					mergeKids(x, i-1)
					i--
				}
			}
		}
		x = x.kids[i]
	}
}

func (s *sortedSet) remove(k int64) {
	if s.root == nil {
		return
	}
	if deleteFrom(s.root, k) {
		s.size--
	}
	if s.root.n == 0 {
		if s.root.leaf {
			s.root = nil
		} else {
			s.root = s.root.kids[0]
		}
	}
}

func collectKeys(x *btNode, out []int64) []int64 {
	if x == nil {
		return out
	}
	if x.leaf {
		return append(out, x.keys[:x.n]...)
	}
	for i := 0; i < x.n; i++ {
		out = collectKeys(x.kids[i], out)
		out = append(out, x.keys[i])
	}
	return collectKeys(x.kids[x.n], out)
}

func (s *sortedSet) keys(buf []int64) []int64 {
	return collectKeys(s.root, buf[:0])
}

func checkNode(x *btNode, isRoot bool, depth int, leafDepth *int) (int, bool) {
	if !isRoot && (x.n < btMinKeys || x.n > btMaxKeys) {
		return 0, false
	}
	if isRoot && (x.n < 1 || x.n > btMaxKeys) {
		return 0, false
	}
	for i := 1; i < x.n; i++ {
		if x.keys[i-1] >= x.keys[i] {
			return 0, false
		}
	}
	if x.leaf {
		if *leafDepth < 0 {
			*leafDepth = depth
		} else if *leafDepth != depth {
			return 0, false
		}
		return x.n, true
	}
	total := x.n
	for i := 0; i <= x.n; i++ {
		c, ok := checkNode(x.kids[i], false, depth+1, leafDepth)
		if !ok {
			return 0, false
		}
		total += c
	}
	return total, true
}

func (s *sortedSet) sound(keysLen int) bool {
	if s.size != keysLen {
		return false
	}
	if s.root == nil {
		return s.size == 0
	}
	leafDepth := -1
	cnt, ok := checkNode(s.root, true, 0, &leafDepth)
	return ok && cnt == s.size
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % 1000000007
}

func step(s *sortedSet, seed int64, n int) int64 {
	for i := 0; i < n; i++ {
		seed = nextSeed(seed)
		key := (seed >> 8) % 5003
		if (seed>>3)%3 == 0 {
			s.remove(key)
		} else {
			s.insert(key)
		}
	}
	return seed
}

func formatSummary(dst []byte, s *sortedSet, keyBuf []int64) ([]byte, []int64) {
	keys := s.keys(keyBuf)
	var hash int64
	for _, k := range keys {
		hash = mix(hash, k)
	}
	minKey, maxKey := int64(-1), int64(-1)
	if len(keys) > 0 {
		minKey = keys[0]
		maxKey = keys[len(keys)-1]
	}
	hits := 0
	for k := int64(0); k < 5003; k += 7 {
		if s.has(k) {
			hits++
		}
	}
	return fmt.Appendf(dst, "size=%d hash=%d min=%d max=%d hits=%d sound=%t", len(keys), hash, minKey, maxKey, hits, s.sound(len(keys))), keys
}

func main() {
	var s sortedSet
	keyBuf := make([]int64, 0, 5003)

	seed := step(&s, 1, 30000)
	out := make([]byte, 0, 256)
	out, keyBuf = formatSummary(out, &s, keyBuf)
	out = append(out, '\n')

	_ = step(&s, seed, 30000)
	out, _ = formatSummary(out, &s, keyBuf)
	out = append(out, '\n')

	_, _ = os.Stdout.Write(out)
}
