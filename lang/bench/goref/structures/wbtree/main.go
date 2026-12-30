package main

import (
	"fmt"
	"os"
)

const (
	delta = 3
	ratio = 2
)

type wbNode struct {
	key   int64
	left  int32
	right int32
	size  int32
}

type wbTree struct {
	nodes []wbNode
	free  []int32
	root  int32
}

func newWBTree() wbTree {
	nodes := make([]wbNode, 1, 5005) // nodes[0] is leaf sentinel with size 0
	return wbTree{
		nodes: nodes,
		free:  make([]int32, 0, 1024),
	}
}

func (t *wbTree) alloc(k int64) int32 {
	if n := len(t.free); n > 0 {
		id := t.free[n-1]
		t.free = t.free[:n-1]
		t.nodes[id] = wbNode{key: k, size: 1}
		return id
	}
	id := int32(len(t.nodes))
	t.nodes = append(t.nodes, wbNode{key: k, size: 1})
	return id
}

func (t *wbTree) release(id int32) {
	t.free = append(t.free, id)
}

func (t *wbTree) update(id int32) {
	n := &t.nodes[id]
	n.size = t.nodes[n.left].size + t.nodes[n.right].size + 1
}

func (t *wbTree) rotateLeft(id int32) int32 {
	r := t.nodes[id].right
	if r == 0 {
		t.update(id)
		return id
	}
	rl := t.nodes[r].left
	rr := t.nodes[r].right
	if t.nodes[rl].size < ratio*t.nodes[rr].size {
		t.nodes[id].right = rl
		t.update(id)
		t.nodes[r].left = id
		t.update(r)
		return r
	}
	if rl == 0 {
		t.update(id)
		return id
	}
	t.nodes[id].right = t.nodes[rl].left
	t.nodes[r].left = t.nodes[rl].right
	t.update(id)
	t.update(r)
	t.nodes[rl].left = id
	t.nodes[rl].right = r
	t.update(rl)
	return rl
}

func (t *wbTree) rotateRight(id int32) int32 {
	l := t.nodes[id].left
	if l == 0 {
		t.update(id)
		return id
	}
	ll := t.nodes[l].left
	lr := t.nodes[l].right
	if t.nodes[lr].size < ratio*t.nodes[ll].size {
		t.nodes[id].left = lr
		t.update(id)
		t.nodes[l].right = id
		t.update(l)
		return l
	}
	if lr == 0 {
		t.update(id)
		return id
	}
	t.nodes[l].right = t.nodes[lr].left
	t.nodes[id].left = t.nodes[lr].right
	t.update(l)
	t.update(id)
	t.nodes[lr].left = l
	t.nodes[lr].right = id
	t.update(lr)
	return lr
}

func (t *wbTree) balance(id int32) int32 {
	a := t.nodes[t.nodes[id].left].size
	b := t.nodes[t.nodes[id].right].size
	if a+b <= 1 {
		t.nodes[id].size = a + b + 1
		return id
	}
	if delta*a < b {
		return t.rotateLeft(id)
	}
	if delta*b < a {
		return t.rotateRight(id)
	}
	t.nodes[id].size = a + b + 1
	return id
}

func (t *wbTree) insertNode(id int32, k int64) int32 {
	if id == 0 {
		return t.alloc(k)
	}
	nk := t.nodes[id].key
	if k < nk {
		l := t.insertNode(t.nodes[id].left, k)
		t.nodes[id].left = l
		return t.balance(id)
	}
	if nk < k {
		r := t.insertNode(t.nodes[id].right, k)
		t.nodes[id].right = r
		return t.balance(id)
	}
	return id
}

func (t *wbTree) insert(k int64) {
	t.root = t.insertNode(t.root, k)
}

func (t *wbTree) extractMin(id int32) (int32, int32) {
	if t.nodes[id].left == 0 {
		return id, t.nodes[id].right
	}
	minID, newL := t.extractMin(t.nodes[id].left)
	t.nodes[id].left = newL
	return minID, t.balance(id)
}

func (t *wbTree) removeNode(id int32, k int64) int32 {
	if id == 0 {
		return 0
	}
	nk := t.nodes[id].key
	if k < nk {
		t.nodes[id].left = t.removeNode(t.nodes[id].left, k)
		return t.balance(id)
	}
	if nk < k {
		t.nodes[id].right = t.removeNode(t.nodes[id].right, k)
		return t.balance(id)
	}
	l := t.nodes[id].left
	r := t.nodes[id].right
	if l == 0 {
		t.release(id)
		return r
	}
	if r == 0 {
		t.release(id)
		return l
	}
	minID, newR := t.extractMin(r)
	t.nodes[id].key = t.nodes[minID].key
	t.release(minID)
	t.nodes[id].right = newR
	return t.balance(id)
}

func (t *wbTree) remove(k int64) {
	t.root = t.removeNode(t.root, k)
}

func (t *wbTree) has(k int64) bool {
	id := t.root
	nodes := t.nodes
	for id != 0 {
		nk := nodes[id].key
		if k < nk {
			id = nodes[id].left
		} else if nk < k {
			id = nodes[id].right
		} else {
			return true
		}
	}
	return false
}

func (t *wbTree) collectKeys(id int32, out []int64) []int64 {
	if id == 0 {
		return out
	}
	n := t.nodes[id]
	out = t.collectKeys(n.left, out)
	out = append(out, n.key)
	return t.collectKeys(n.right, out)
}

func (t *wbTree) keys(buf []int64) []int64 {
	return t.collectKeys(t.root, buf[:0])
}

func (t *wbTree) soundNode(id int32) bool {
	if id == 0 {
		return true
	}
	n := t.nodes[id]
	a := t.nodes[n.left].size
	b := t.nodes[n.right].size
	return n.size == a+b+1 &&
		(a+b <= 1 || (a <= delta*b && b <= delta*a)) &&
		t.soundNode(n.left) && t.soundNode(n.right)
}

func (t *wbTree) sound() bool {
	return t.soundNode(t.root)
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % 1000000007
}

func step(t *wbTree, seed int64, n int) int64 {
	for i := 0; i < n; i++ {
		seed = nextSeed(seed)
		key := (seed >> 8) % 5003
		if (seed>>3)%3 == 0 {
			t.remove(key)
		} else {
			t.insert(key)
		}
	}
	return seed
}

func formatSummary(dst []byte, t *wbTree, keyBuf []int64) ([]byte, []int64) {
	keys := t.keys(keyBuf)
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
	return fmt.Appendf(dst, "size=%d hash=%d min=%d max=%d hits=%d sound=%t", len(keys), hash, minKey, maxKey, hits, t.sound()), keys
}

func main() {
	t := newWBTree()
	keyBuf := make([]int64, 0, 5003)

	seed := step(&t, 1, 30000)
	out := make([]byte, 0, 256)
	out, keyBuf = formatSummary(out, &t, keyBuf)
	out = append(out, '\n')

	_ = step(&t, seed, 30000)
	out, _ = formatSummary(out, &t, keyBuf)
	out = append(out, '\n')

	_, _ = os.Stdout.Write(out)
}
