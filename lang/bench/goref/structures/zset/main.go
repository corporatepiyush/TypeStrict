package main

import (
	"fmt"
	"os"
)

const (
	btDegree   = 16
	btMaxKeys  = 2*btDegree - 1
	btMinKeys  = btDegree - 1
	btMaxKids  = 2 * btDegree
	memberBits = 20
	memberMask = (uint64(1) << memberBits) - 1
	span       = 100000
)

func packRank(score, member int64) uint64 {
	return (uint64(score) << memberBits) | uint64(member)
}

type btNode struct {
	leaf bool
	n    int
	keys [btMaxKeys]uint64
	kids [btMaxKids]*btNode
}

func (n *btNode) find(k uint64) (int, bool) {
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

type orderTree struct {
	root *btNode
	size int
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

func (t *orderTree) insert(k uint64) {
	if t.root == nil {
		r := &btNode{leaf: true, n: 1}
		r.keys[0] = k
		t.root = r
		t.size = 1
		return
	}
	if t.root.n == btMaxKeys {
		nr := &btNode{leaf: false}
		nr.kids[0] = t.root
		splitChild(nr, 0)
		t.root = nr
	}
	x := t.root
	for {
		i, found := x.find(k)
		if found {
			return
		}
		if x.leaf {
			copy(x.keys[i+1:x.n+1], x.keys[i:x.n])
			x.keys[i] = k
			x.n++
			t.size++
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

func deleteFrom(x *btNode, k uint64) bool {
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

func (t *orderTree) remove(k uint64) {
	if t.root == nil {
		return
	}
	if deleteFrom(t.root, k) {
		t.size--
	}
	if t.root.n == 0 {
		if t.root.leaf {
			t.root = nil
		} else {
			t.root = t.root.kids[0]
		}
	}
}

func foldAll(x *btNode, hash int64) int64 {
	if x == nil {
		return hash
	}
	if x.leaf {
		for i := 0; i < x.n; i++ {
			hash = mix(hash, int64(x.keys[i]&memberMask))
		}
		return hash
	}
	for i := 0; i < x.n; i++ {
		hash = foldAll(x.kids[i], hash)
		hash = mix(hash, int64(x.keys[i]&memberMask))
	}
	return foldAll(x.kids[x.n], hash)
}

func foldRange(x *btNode, lo, hi uint64, hash int64) int64 {
	if x == nil {
		return hash
	}
	i, _ := x.find(lo)
	if x.leaf {
		for ; i < x.n && x.keys[i] <= hi; i++ {
			hash = mix(hash, int64(x.keys[i]&memberMask))
		}
		return hash
	}
	for i < x.n {
		hash = foldRange(x.kids[i], lo, hi, hash)
		k := x.keys[i]
		if k > hi {
			return hash
		}
		hash = mix(hash, int64(k&memberMask))
		i++
	}
	return foldRange(x.kids[x.n], lo, hi, hash)
}

type zset struct {
	scores map[int64]int64
	order  orderTree
}

func newZSet() zset {
	return zset{
		scores: make(map[int64]int64, 5000),
	}
}

func (z *zset) put(member, score int64) {
	if old, ok := z.scores[member]; ok {
		if old == score {
			return
		}
		z.order.remove(packRank(old, member))
	}
	z.scores[member] = score
	z.order.insert(packRank(score, member))
}

func (z *zset) drop(member int64) {
	if old, ok := z.scores[member]; ok {
		delete(z.scores, member)
		z.order.remove(packRank(old, member))
	}
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % 1000000007
}

func main() {
	z := newZSet()
	seed := int64(11)
	for i := 0; i < 60000; i++ {
		seed = nextSeed(seed)
		member := (seed >> 8) % 5000
		score := (seed >> 4) % 100000
		if (seed>>3)%6 == 0 {
			z.drop(member)
		} else {
			z.put(member, score)
		}
	}

	all := foldAll(z.order.root, 0)
	var probe int64
	for i := int64(0); i < 2000; i++ {
		low := (i * 997) % 100000
		probe = foldRange(z.order.root, packRank(low, 0), packRank(low+200, span-1), probe)
	}

	out := fmt.Appendf(make([]byte, 0, 128), "%d %d %d %d\n", len(z.scores), z.order.size, all, probe)
	_, _ = os.Stdout.Write(out)
}
