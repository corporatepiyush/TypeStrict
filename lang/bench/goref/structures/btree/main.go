package main

import "fmt"

const (
	degree   = 8
	fullSize = 2*degree - 1 // 15
	maxKids  = 2 * degree   // 16
)

type btreeNode struct {
	keys  [fullSize]int64
	kids  [maxKids]*btreeNode
	nkeys int
	leaf  bool
}

type btree struct {
	root *btreeNode
}

func newBTree() *btree {
	return &btree{root: &btreeNode{leaf: true}}
}

func (n *btreeNode) pos(k int64) int {
	i := 0
	for i < n.nkeys && n.keys[i] < k {
		i++
	}
	return i
}

func (t *btree) has(k int64) bool {
	n := t.root
	for {
		i := n.pos(k)
		if i < n.nkeys && n.keys[i] == k {
			return true
		}
		if n.leaf {
			return false
		}
		n = n.kids[i]
	}
}

func splitChild(parent *btreeNode, i int) {
	child := parent.kids[i]
	right := &btreeNode{
		leaf:  child.leaf,
		nkeys: degree - 1,
	}
	copy(right.keys[:degree-1], child.keys[degree:fullSize])
	if !child.leaf {
		copy(right.kids[:degree], child.kids[degree:maxKids])
		for j := degree; j < maxKids; j++ {
			child.kids[j] = nil
		}
	}
	median := child.keys[degree-1]
	child.nkeys = degree - 1

	copy(parent.keys[i+1:parent.nkeys+1], parent.keys[i:parent.nkeys])
	parent.keys[i] = median
	copy(parent.kids[i+2:parent.nkeys+2], parent.kids[i+1:parent.nkeys+1])
	parent.kids[i+1] = right
	parent.nkeys++
}

func insertNonFull(n *btreeNode, k int64) {
	for {
		i := n.pos(k)
		if i < n.nkeys && n.keys[i] == k {
			return
		}
		if n.leaf {
			copy(n.keys[i+1:n.nkeys+1], n.keys[i:n.nkeys])
			n.keys[i] = k
			n.nkeys++
			return
		}
		if n.kids[i].nkeys == fullSize {
			splitChild(n, i)
			if n.keys[i] == k {
				return
			}
			if k > n.keys[i] {
				i++
			}
		}
		n = n.kids[i]
	}
}

func (t *btree) insert(k int64) {
	if t.root.nkeys == fullSize {
		oldRoot := t.root
		newRoot := &btreeNode{leaf: false}
		newRoot.kids[0] = oldRoot
		splitChild(newRoot, 0)
		t.root = newRoot
	}
	insertNonFull(t.root, k)
}

func mergeChild(parent *btreeNode, i int) {
	left := parent.kids[i]
	right := parent.kids[i+1]
	ln := left.nkeys
	left.keys[ln] = parent.keys[i]
	copy(left.keys[ln+1:], right.keys[:right.nkeys])
	if !left.leaf {
		copy(left.kids[ln+1:], right.kids[:right.nkeys+1])
	}
	left.nkeys = ln + 1 + right.nkeys

	copy(parent.keys[i:parent.nkeys-1], parent.keys[i+1:parent.nkeys])
	copy(parent.kids[i+1:parent.nkeys], parent.kids[i+2:parent.nkeys+1])
	parent.kids[parent.nkeys] = nil
	parent.nkeys--
}

func borrowFromLeft(parent *btreeNode, i int) {
	child := parent.kids[i]
	left := parent.kids[i-1]
	copy(child.keys[1:child.nkeys+1], child.keys[0:child.nkeys])
	child.keys[0] = parent.keys[i-1]
	if !child.leaf {
		copy(child.kids[1:child.nkeys+2], child.kids[0:child.nkeys+1])
		child.kids[0] = left.kids[left.nkeys]
		left.kids[left.nkeys] = nil
	}
	child.nkeys++
	parent.keys[i-1] = left.keys[left.nkeys-1]
	left.nkeys--
}

func borrowFromRight(parent *btreeNode, i int) {
	child := parent.kids[i]
	right := parent.kids[i+1]
	child.keys[child.nkeys] = parent.keys[i]
	if !child.leaf {
		child.kids[child.nkeys+1] = right.kids[0]
	}
	child.nkeys++
	parent.keys[i] = right.keys[0]
	copy(right.keys[0:right.nkeys-1], right.keys[1:right.nkeys])
	if !right.leaf {
		copy(right.kids[0:right.nkeys], right.kids[1:right.nkeys+1])
		right.kids[right.nkeys] = nil
	}
	right.nkeys--
}

func largest(n *btreeNode) int64 {
	for !n.leaf {
		n = n.kids[n.nkeys]
	}
	return n.keys[n.nkeys-1]
}

func smallest(n *btreeNode) int64 {
	for !n.leaf {
		n = n.kids[0]
	}
	return n.keys[0]
}

func removeFrom(n *btreeNode, k int64) {
	i := n.pos(k)
	if n.leaf {
		if i < n.nkeys && n.keys[i] == k {
			copy(n.keys[i:n.nkeys-1], n.keys[i+1:n.nkeys])
			n.nkeys--
		}
		return
	}
	if i < n.nkeys && n.keys[i] == k {
		if n.kids[i].nkeys >= degree {
			pred := largest(n.kids[i])
			n.keys[i] = pred
			removeFrom(n.kids[i], pred)
		} else if n.kids[i+1].nkeys >= degree {
			succ := smallest(n.kids[i+1])
			n.keys[i] = succ
			removeFrom(n.kids[i+1], succ)
		} else {
			mergeChild(n, i)
			removeFrom(n.kids[i], k)
		}
		return
	}
	if n.kids[i].nkeys < degree {
		if i > 0 && n.kids[i-1].nkeys >= degree {
			borrowFromLeft(n, i)
		} else if i < n.nkeys && n.kids[i+1].nkeys >= degree {
			borrowFromRight(n, i)
		} else if i < n.nkeys {
			mergeChild(n, i)
		} else {
			mergeChild(n, i-1)
			i--
		}
	}
	removeFrom(n.kids[i], k)
}

func (t *btree) remove(k int64) {
	removeFrom(t.root, k)
	if t.root.nkeys == 0 && !t.root.leaf {
		t.root = t.root.kids[0]
	}
}

func collectKeys(n *btreeNode, out *[]int64) {
	if n.leaf {
		*out = append(*out, n.keys[:n.nkeys]...)
		return
	}
	for i := 0; i < n.nkeys; i++ {
		collectKeys(n.kids[i], out)
		*out = append(*out, n.keys[i])
	}
	collectKeys(n.kids[n.nkeys], out)
}

func checkDepth(n *btreeNode, isRoot bool) int {
	if n.nkeys > fullSize || (!isRoot && n.nkeys < degree-1) {
		return -1
	}
	for i := 1; i < n.nkeys; i++ {
		if n.keys[i-1] >= n.keys[i] {
			return -1
		}
	}
	if n.leaf {
		return 1
	}
	level := checkDepth(n.kids[0], false)
	if level < 0 {
		return -1
	}
	for i := 1; i <= n.nkeys; i++ {
		if checkDepth(n.kids[i], false) != level {
			return -1
		}
	}
	return level + 1
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) % 2147483648
}

func pick(seed, r int64) int64 {
	return (seed >> 8) % r
}

func mix(h, v int64) int64 {
	return (h*131 + v) % 1000000007
}

func runSteps(t *btree, seed int64, n int) int64 {
	for i := 0; i < n; i++ {
		seed = nextSeed(seed)
		key := pick(seed, 5003)
		if (seed>>3)%3 == 0 {
			t.remove(key)
		} else {
			t.insert(key)
		}
	}
	return seed
}

func printSummary(t *btree) {
	keys := make([]int64, 0, 4096)
	collectKeys(t.root, &keys)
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
		if t.has(k) {
			hits++
		}
	}
	sound := checkDepth(t.root, true) > 0
	fmt.Printf("size=%d hash=%d min=%d max=%d hits=%d sound=%t\n", len(keys), hash, minKey, maxKey, hits, sound)
}

func main() {
	t := newBTree()
	seed := runSteps(t, 1, 30000)
	printSummary(t)
	runSteps(t, seed, 30000)
	printSummary(t)
}
