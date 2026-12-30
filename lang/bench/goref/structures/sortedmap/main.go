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

func (nd *btNode) inc(key int) (bool, bool, int, int, *btNode) {
	i, found := nd.find(key)
	if found {
		nd.vals[i]++
		return false, false, 0, 0, nil
	}
	if nd.leaf {
		copy(nd.keys[i+1:nd.n+1], nd.keys[i:nd.n])
		copy(nd.vals[i+1:nd.n+1], nd.vals[i:nd.n])
		nd.keys[i] = key
		nd.vals[i] = 1
		nd.n++
		if nd.n > btMaxItems {
			mk, mv, r := nd.split()
			return true, true, mk, mv, r
		}
		return true, false, 0, 0, nil
	}

	added, didSplit, mk, mv, right := nd.children[i].inc(key)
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

type sortedMap struct {
	root  *btNode
	count int
}

func (m *sortedMap) inc(key int) {
	if m.root == nil {
		m.root = &btNode{n: 1, leaf: true}
		m.root.keys[0] = key
		m.root.vals[0] = 1
		m.count = 1
		return
	}
	added, didSplit, mk, mv, right := m.root.inc(key)
	if added {
		m.count++
	}
	if didSplit {
		nr := &btNode{n: 1, leaf: false}
		nr.keys[0] = mk
		nr.vals[0] = mv
		nr.children[0] = m.root
		nr.children[1] = right
		m.root = nr
	}
}

func (m *sortedMap) remove(key int) {
	if m.root == nil {
		return
	}
	if !m.root.remove(key) {
		return
	}
	m.count--
	if m.root.n == 0 {
		if m.root.leaf {
			m.root = nil
		} else {
			m.root = m.root.children[0]
		}
	}
}

func (m *sortedMap) firstKey() int {
	if m.root == nil {
		return -1
	}
	nd := m.root
	for !nd.leaf {
		nd = nd.children[0]
	}
	return nd.keys[0]
}

func (m *sortedMap) lastKey() int {
	if m.root == nil {
		return -1
	}
	nd := m.root
	for !nd.leaf {
		nd = nd.children[nd.n]
	}
	return nd.keys[nd.n-1]
}

func (m *sortedMap) floorKey(key int) int {
	best := -1
	nd := m.root
	for nd != nil {
		i, eq := nd.find(key)
		if eq {
			return nd.keys[i]
		}
		if i > 0 {
			best = nd.keys[i-1]
		}
		if nd.leaf {
			break
		}
		nd = nd.children[i]
	}
	return best
}

func (m *sortedMap) ceilingKey(key int) int {
	best := -1
	nd := m.root
	for nd != nil {
		i, eq := nd.find(key)
		if eq {
			return nd.keys[i]
		}
		if i < nd.n {
			best = nd.keys[i]
		}
		if nd.leaf {
			break
		}
		nd = nd.children[i]
	}
	return best
}

func sumBetween(nd *btNode, lo, hi int) int {
	if nd == nil {
		return 0
	}
	total := 0
	i, eq := nd.find(lo)
	for {
		if !nd.leaf && !(eq && i < nd.n && nd.keys[i] == lo) {
			total += sumBetween(nd.children[i], lo, hi)
		}
		if i >= nd.n || nd.keys[i] > hi {
			return total
		}
		total += nd.vals[i]
		i++
	}
}

func foldEntries(nd *btNode, acc int64) int64 {
	if nd == nil {
		return acc
	}
	for i := 0; i < nd.n; i++ {
		if !nd.leaf {
			acc = foldEntries(nd.children[i], acc)
		}
		acc = mix(acc, int64(nd.keys[i]+nd.vals[i]))
	}
	if !nd.leaf {
		acc = foldEntries(nd.children[nd.n], acc)
	}
	return acc
}

func main() {
	var m sortedMap
	var seed int64 = 9
	for i := 0; i < 60000; i++ {
		seed = nextSeed(seed)
		key := pick(seed, 100003)
		if (seed>>3)%4 == 0 {
			m.remove(key)
		} else {
			m.inc(key)
		}
	}

	total := foldEntries(m.root, 0)
	var hash int64
	for i := 0; i < 3000; i++ {
		at := (i * 37) % 100103
		fl := m.floorKey(at)
		ce := m.ceilingKey(at)
		in := sumBetween(m.root, at, at+50)
		hash = mix(mix(mix(hash, int64(fl)), int64(ce)), int64(in))
	}
	fmt.Printf("%d %d %d %d %d\n", m.count, m.firstKey(), m.lastKey(), total, hash)
}
