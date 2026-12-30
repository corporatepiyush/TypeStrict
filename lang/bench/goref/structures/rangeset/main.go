package main

import "fmt"

const (
	lcgMul = 1103515245
	lcgAdd = 12345
	lcgMod = 1<<31 - 1
)

func nextSeed(seed int64) int64 {
	return (seed*lcgMul + lcgAdd) & lcgMod
}

func pick(seed int64, r int) int {
	return int((seed >> 8) % int64(r))
}

const (
	btDegree   = 16
	btMinItems = btDegree - 1
	btMaxItems = 2*btDegree - 1
	btMaxChild = 2 * btDegree
)

type btNode struct {
	n        int
	leaf     bool
	keys     [btMaxItems + 1]int
	vals     [btMaxItems + 1]int
	children [btMaxChild + 1]*btNode
}

func (nd *btNode) find(key int) (int, bool) {
	lo, hi := 0, nd.n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if nd.keys[mid] < key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < nd.n && nd.keys[lo] == key {
		return lo, true
	}
	return lo, false
}

func (nd *btNode) split() (int, int, *btNode) {
	mid := btDegree
	medK := nd.keys[mid]
	medV := nd.vals[mid]
	right := &btNode{
		n:    nd.n - mid - 1,
		leaf: nd.leaf,
	}
	copy(right.keys[:right.n], nd.keys[mid+1:nd.n])
	copy(right.vals[:right.n], nd.vals[mid+1:nd.n])
	if !nd.leaf {
		copy(right.children[:right.n+1], nd.children[mid+1:nd.n+1])
		for i := mid + 1; i <= nd.n; i++ {
			nd.children[i] = nil
		}
	}
	nd.n = mid
	return medK, medV, right
}

func (nd *btNode) insert(key, val int) (bool, bool, int, int, *btNode) {
	i, found := nd.find(key)
	if found {
		nd.vals[i] = val
		return false, false, 0, 0, nil
	}
	if nd.leaf {
		copy(nd.keys[i+1:nd.n+1], nd.keys[i:nd.n])
		copy(nd.vals[i+1:nd.n+1], nd.vals[i:nd.n])
		nd.keys[i] = key
		nd.vals[i] = val
		nd.n++
		if nd.n > btMaxItems {
			mk, mv, r := nd.split()
			return true, true, mk, mv, r
		}
		return true, false, 0, 0, nil
	}

	added, didSplit, mk, mv, right := nd.children[i].insert(key, val)
	if !didSplit {
		return added, false, 0, 0, nil
	}
	copy(nd.keys[i+1:nd.n+1], nd.keys[i:nd.n])
	copy(nd.vals[i+1:nd.n+1], nd.vals[i:nd.n])
	copy(nd.children[i+2:nd.n+2], nd.children[i+1:nd.n+1])
	nd.keys[i] = mk
	nd.vals[i] = mv
	nd.children[i+1] = right
	nd.n++
	if nd.n > btMaxItems {
		sk, sv, sr := nd.split()
		return added, true, sk, sv, sr
	}
	return added, false, 0, 0, nil
}

func (nd *btNode) fixUnderflow(i int) {
	child := nd.children[i]
	if i > 0 && nd.children[i-1].n > btMinItems {
		left := nd.children[i-1]
		copy(child.keys[1:child.n+1], child.keys[:child.n])
		copy(child.vals[1:child.n+1], child.vals[:child.n])
		child.keys[0] = nd.keys[i-1]
		child.vals[0] = nd.vals[i-1]
		if !child.leaf {
			copy(child.children[1:child.n+2], child.children[:child.n+1])
			child.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		child.n++
		nd.keys[i-1] = left.keys[left.n-1]
		nd.vals[i-1] = left.vals[left.n-1]
		left.n--
		return
	}
	if i < nd.n && nd.children[i+1].n > btMinItems {
		right := nd.children[i+1]
		child.keys[child.n] = nd.keys[i]
		child.vals[child.n] = nd.vals[i]
		if !child.leaf {
			child.children[child.n+1] = right.children[0]
		}
		child.n++
		nd.keys[i] = right.keys[0]
		nd.vals[i] = right.vals[0]
		copy(right.keys[:right.n-1], right.keys[1:right.n])
		copy(right.vals[:right.n-1], right.vals[1:right.n])
		if !right.leaf {
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		right.n--
		return
	}
	if i == nd.n {
		i--
	}
	left := nd.children[i]
	right := nd.children[i+1]
	left.keys[left.n] = nd.keys[i]
	left.vals[left.n] = nd.vals[i]
	copy(left.keys[left.n+1:], right.keys[:right.n])
	copy(left.vals[left.n+1:], right.vals[:right.n])
	if !left.leaf {
		copy(left.children[left.n+1:], right.children[:right.n+1])
	}
	left.n += 1 + right.n
	copy(nd.keys[i:nd.n-1], nd.keys[i+1:nd.n])
	copy(nd.vals[i:nd.n-1], nd.vals[i+1:nd.n])
	copy(nd.children[i+1:nd.n], nd.children[i+2:nd.n+1])
	nd.children[nd.n] = nil
	nd.n--
}

func (nd *btNode) removeMax() (int, int) {
	if nd.leaf {
		nd.n--
		return nd.keys[nd.n], nd.vals[nd.n]
	}
	k, v := nd.children[nd.n].removeMax()
	if nd.children[nd.n].n < btMinItems {
		nd.fixUnderflow(nd.n)
	}
	return k, v
}

func (nd *btNode) remove(key int) bool {
	i, found := nd.find(key)
	if nd.leaf {
		if !found {
			return false
		}
		copy(nd.keys[i:nd.n-1], nd.keys[i+1:nd.n])
		copy(nd.vals[i:nd.n-1], nd.vals[i+1:nd.n])
		nd.n--
		return true
	}
	if found {
		k, v := nd.children[i].removeMax()
		nd.keys[i] = k
		nd.vals[i] = v
		if nd.children[i].n < btMinItems {
			nd.fixUnderflow(i)
		}
		return true
	}
	if !nd.children[i].remove(key) {
		return false
	}
	if nd.children[i].n < btMinItems {
		nd.fixUnderflow(i)
	}
	return true
}

type interval struct {
	start int
	end   int
}

type rangeSet struct {
	root  *btNode
	count int
	tmp   []interval
}

func (s *rangeSet) set(key, val int) {
	if s.root == nil {
		s.root = &btNode{n: 1, leaf: true}
		s.root.keys[0] = key
		s.root.vals[0] = val
		s.count = 1
		return
	}
	added, didSplit, mk, mv, right := s.root.insert(key, val)
	if added {
		s.count++
	}
	if didSplit {
		nr := &btNode{n: 1, leaf: false}
		nr.keys[0] = mk
		nr.vals[0] = mv
		nr.children[0] = s.root
		nr.children[1] = right
		s.root = nr
	}
}

func (s *rangeSet) deleteKey(key int) {
	if s.root == nil {
		return
	}
	if !s.root.remove(key) {
		return
	}
	s.count--
	if s.root.n == 0 {
		if s.root.leaf {
			s.root = nil
		} else {
			s.root = s.root.children[0]
		}
	}
}

func (s *rangeSet) floor(key int) (int, int, bool) {
	var bk, bv int
	ok := false
	nd := s.root
	for nd != nil {
		i, eq := nd.find(key)
		if eq {
			return nd.keys[i], nd.vals[i], true
		}
		if i > 0 {
			bk = nd.keys[i-1]
			bv = nd.vals[i-1]
			ok = true
		}
		if nd.leaf {
			break
		}
		nd = nd.children[i]
	}
	return bk, bv, ok
}

func (s *rangeSet) collectBetween(nd *btNode, lo, hi int) {
	if nd == nil {
		return
	}
	i, eq := nd.find(lo)
	for {
		if !nd.leaf && !(eq && i < nd.n && nd.keys[i] == lo) {
			s.collectBetween(nd.children[i], lo, hi)
		}
		if i >= nd.n || nd.keys[i] > hi {
			return
		}
		s.tmp = append(s.tmp, interval{start: nd.keys[i], end: nd.vals[i]})
		i++
	}
}

func (s *rangeSet) add(from, to int) {
	low := from
	if k, end, ok := s.floor(from); ok && from <= end {
		low = k
	}
	s.tmp = s.tmp[:0]
	s.collectBetween(s.root, low, to)
	high := to
	for _, iv := range s.tmp {
		if iv.end > high {
			high = iv.end
		}
		s.deleteKey(iv.start)
	}
	s.set(low, high)
}

func (s *rangeSet) remove(from, to int) {
	low := from
	if k, end, ok := s.floor(from); ok && from < end {
		low = k
	}
	if low > to-1 {
		return
	}
	s.tmp = s.tmp[:0]
	s.collectBetween(s.root, low, to-1)
	for _, iv := range s.tmp {
		s.deleteKey(iv.start)
		if iv.start < from {
			end := from
			if iv.end < end {
				end = iv.end
			}
			s.set(iv.start, end)
		}
		if to < iv.end {
			start := to
			if iv.start > start {
				start = iv.start
			}
			s.set(start, iv.end)
		}
	}
}

func (s *rangeSet) contains(x int) bool {
	_, end, ok := s.floor(x)
	return ok && x < end
}

func sumLengths(nd *btNode) int {
	if nd == nil {
		return 0
	}
	total := 0
	for i := 0; i < nd.n; i++ {
		if !nd.leaf {
			total += sumLengths(nd.children[i])
		}
		total += nd.vals[i] - nd.keys[i]
	}
	if !nd.leaf {
		total += sumLengths(nd.children[nd.n])
	}
	return total
}

func main() {
	s := &rangeSet{tmp: make([]interval, 0, 64)}
	var seed int64 = 31
	for i := 0; i < 20000; i++ {
		a := nextSeed(seed)
		b := nextSeed(a)
		from := pick(a, 199000)
		to := from + pick(b, 400) + 1
		if (b>>3)%3 == 0 {
			s.remove(from, to)
		} else {
			s.add(from, to)
		}
		seed = b
	}

	size := sumLengths(s.root)
	hits := 0
	for i := 0; i < 20000; i++ {
		if s.contains((i * 11) % 200000) {
			hits++
		}
	}
	fmt.Printf("%d %d %d\n", s.count, size, hits)
}
