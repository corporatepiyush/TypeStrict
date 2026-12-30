package main

import "fmt"

const (
	lcgMul = 1103515245
	lcgAdd = 12345
	lcgMod = 1<<31 - 1
	mixMod = 1000000007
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

type span struct {
	end   int
	value int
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
	vals     [btMaxItems + 1]span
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

func (nd *btNode) split() (int, span, *btNode) {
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

func (nd *btNode) insert(key int, val span) (bool, int, span, *btNode) {
	i, found := nd.find(key)
	if found {
		nd.vals[i] = val
		return false, 0, span{}, nil
	}
	if nd.leaf {
		copy(nd.keys[i+1:nd.n+1], nd.keys[i:nd.n])
		copy(nd.vals[i+1:nd.n+1], nd.vals[i:nd.n])
		nd.keys[i] = key
		nd.vals[i] = val
		nd.n++
		if nd.n > btMaxItems {
			mk, mv, r := nd.split()
			return true, mk, mv, r
		}
		return false, 0, span{}, nil
	}

	didSplit, mk, mv, right := nd.children[i].insert(key, val)
	if !didSplit {
		return false, 0, span{}, nil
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
		return true, sk, sv, sr
	}
	return false, 0, span{}, nil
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

func (nd *btNode) removeMax() (int, span) {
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

type rangeMap struct {
	root *btNode
	tmp  []int
}

func (m *rangeMap) set(key int, val span) {
	if m.root == nil {
		m.root = &btNode{n: 1, leaf: true}
		m.root.keys[0] = key
		m.root.vals[0] = val
		return
	}
	didSplit, mk, mv, right := m.root.insert(key, val)
	if didSplit {
		nr := &btNode{n: 1, leaf: false}
		nr.keys[0] = mk
		nr.vals[0] = mv
		nr.children[0] = m.root
		nr.children[1] = right
		m.root = nr
	}
}

func (m *rangeMap) remove(key int) {
	if m.root == nil {
		return
	}
	if !m.root.remove(key) {
		return
	}
	if m.root.n == 0 {
		if m.root.leaf {
			m.root = nil
		} else {
			m.root = m.root.children[0]
		}
	}
}

func (m *rangeMap) floorPtr(key int) (int, *span, bool) {
	var bk int
	var bp *span
	nd := m.root
	for nd != nil {
		i, eq := nd.find(key)
		if eq {
			return nd.keys[i], &nd.vals[i], true
		}
		if i > 0 {
			bk = nd.keys[i-1]
			bp = &nd.vals[i-1]
		}
		if nd.leaf {
			break
		}
		nd = nd.children[i]
	}
	return bk, bp, bp != nil
}

func (m *rangeMap) collectBetween(nd *btNode, lo, hi int) {
	if nd == nil {
		return
	}
	i, eq := nd.find(lo)
	for {
		if !nd.leaf && !(eq && i < nd.n && nd.keys[i] == lo) {
			m.collectBetween(nd.children[i], lo, hi)
		}
		if i >= nd.n || nd.keys[i] > hi {
			return
		}
		m.tmp = append(m.tmp, nd.keys[i])
		i++
	}
}

func (m *rangeMap) cut(at int) {
	start, sp, ok := m.floorPtr(at)
	if ok && start < at && at < sp.end {
		orig := *sp
		sp.end = at
		m.set(at, orig)
	}
}

func (m *rangeMap) assign(from, to, value int) {
	m.cut(from)
	m.cut(to)
	if from <= to-1 {
		m.tmp = m.tmp[:0]
		m.collectBetween(m.root, from, to-1)
		for _, k := range m.tmp {
			m.remove(k)
		}
	}
	m.set(from, span{end: to, value: value})
}

func (m *rangeMap) at(x int) int {
	_, sp, ok := m.floorPtr(x)
	if ok && x < sp.end {
		return sp.value
	}
	return -1
}

func sumCovered(nd *btNode) int64 {
	if nd == nil {
		return 0
	}
	var total int64
	for i := 0; i < nd.n; i++ {
		if !nd.leaf {
			total += sumCovered(nd.children[i])
		}
		total += int64(nd.vals[i].end - nd.keys[i])
	}
	if !nd.leaf {
		total += sumCovered(nd.children[nd.n])
	}
	return total
}

func main() {
	m := &rangeMap{tmp: make([]int, 0, 64)}
	var seed int64 = 21
	for i := 0; i < 20000; i++ {
		a := nextSeed(seed)
		b := nextSeed(a)
		from := pick(a, 999000)
		length := pick(b, 997) + 1
		m.assign(from, from+length, i)
		seed = b
	}

	covered := sumCovered(m.root)
	var hash int64
	for i := 0; i < 50000; i++ {
		hash = mix(hash, int64(m.at((i*7919)%1000000)+1))
	}
	fmt.Printf("%d %d\n", covered, hash)
}
