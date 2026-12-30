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

type rbNode struct {
	key   int
	red   bool
	left  *rbNode
	right *rbNode
}

type rbTree struct {
	root *rbNode
	free *rbNode
}

func (t *rbTree) alloc(key int) *rbNode {
	if t.free != nil {
		n := t.free
		t.free = n.left
		n.key = key
		n.red = true
		n.left = nil
		n.right = nil
		return n
	}
	return &rbNode{key: key, red: true}
}

func (t *rbTree) recycle(n *rbNode) {
	n.left = t.free
	n.right = nil
	t.free = n
}

func isRed(n *rbNode) bool {
	return n != nil && n.red
}

func isBlack(n *rbNode) bool {
	return n != nil && !n.red
}

// balance implements Okasaki's 4-way red-black rotation in-place on black node n.
func balance(n *rbNode) *rbNode {
	a := n.left
	b := n.right
	if isRed(a) {
		if isRed(b) {
			a.red = false
			b.red = false
			n.red = true
			return n
		}
		if ll := a.left; isRed(ll) {
			ll.red = false
			n.left = a.right
			n.red = false
			a.left = ll
			a.right = n
			a.red = true
			return a
		}
		if lr := a.right; isRed(lr) {
			a.right = lr.left
			a.red = false
			n.left = lr.right
			n.red = false
			lr.left = a
			lr.right = n
			lr.red = true
			return lr
		}
	}
	if isRed(b) {
		if rr := b.right; isRed(rr) {
			rr.red = false
			n.right = b.left
			n.red = false
			b.left = n
			b.right = rr
			b.red = true
			return b
		}
		if rl := b.left; isRed(rl) {
			n.right = rl.left
			n.red = false
			b.left = rl.right
			b.red = false
			rl.left = n
			rl.right = b
			rl.red = true
			return rl
		}
	}
	n.red = false
	return n
}

func (t *rbTree) ins(n *rbNode, k int) *rbNode {
	if n == nil {
		return t.alloc(k)
	}
	if k < n.key {
		n.left = t.ins(n.left, k)
		if !n.red {
			return balance(n)
		}
		return n
	}
	if k > n.key {
		n.right = t.ins(n.right, k)
		if !n.red {
			return balance(n)
		}
		return n
	}
	return n
}

func (t *rbTree) insert(k int) {
	t.root = t.ins(t.root, k)
	if t.root != nil {
		t.root.red = false
	}
}

func (t *rbTree) has(k int) bool {
	for n := t.root; n != nil; {
		if k < n.key {
			n = n.left
		} else if k > n.key {
			n = n.right
		} else {
			return true
		}
	}
	return false
}

// balLeft / balRight / fuse implement Kahrs's red-black deletion in-place.
func balLeft(n *rbNode) *rbNode {
	a := n.left
	b := n.right
	if isRed(a) {
		a.red = false
		n.red = true
		return n
	}
	if isBlack(b) {
		b.red = true
		return balance(n)
	}
	if isRed(b) && isBlack(b.left) {
		rl := b.left
		n.right = rl.left
		n.red = false
		b.left = rl.right
		if b.right != nil {
			b.right.red = true
		}
		b.red = false
		rl.left = n
		rl.right = balance(b)
		rl.red = true
		return rl
	}
	n.red = false
	return n
}

func balRight(n *rbNode) *rbNode {
	a := n.left
	b := n.right
	if isRed(b) {
		b.red = false
		n.red = true
		return n
	}
	if isBlack(a) {
		a.red = true
		return balance(n)
	}
	if isRed(a) && isBlack(a.right) {
		lr := a.right
		n.left = lr.right
		n.red = false
		a.right = lr.left
		if a.left != nil {
			a.left.red = true
		}
		a.red = false
		lr.left = balance(a)
		lr.right = n
		lr.red = true
		return lr
	}
	n.red = false
	return n
}

func fuse(a, b *rbNode) *rbNode {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if a.red && b.red {
		m := fuse(a.right, b.left)
		if isRed(m) {
			a.right = m.left
			b.left = m.right
			m.left = a
			m.right = b
			return m
		}
		b.left = m
		a.right = b
		return a
	}
	if !a.red && !b.red {
		m := fuse(a.right, b.left)
		if isRed(m) {
			a.right = m.left
			b.left = m.right
			m.left = a
			m.right = b
			return m
		}
		b.left = m
		a.right = b
		return balLeft(a)
	}
	if b.red {
		b.left = fuse(a, b.left)
		return b
	}
	a.right = fuse(a.right, b)
	return a
}

func (t *rbTree) del(n *rbNode, k int) (*rbNode, bool) {
	if n == nil {
		return nil, false
	}
	if k < n.key {
		wasBlack := isBlack(n.left)
		nl, ok := t.del(n.left, k)
		if !ok {
			return n, false
		}
		n.left = nl
		if wasBlack {
			return balLeft(n), true
		}
		n.red = true
		return n, true
	}
	if k > n.key {
		wasBlack := isBlack(n.right)
		nr, ok := t.del(n.right, k)
		if !ok {
			return n, false
		}
		n.right = nr
		if wasBlack {
			return balRight(n), true
		}
		n.red = true
		return n, true
	}
	res := fuse(n.left, n.right)
	t.recycle(n)
	return res, true
}

func (t *rbTree) remove(k int) {
	nr, ok := t.del(t.root, k)
	if ok {
		t.root = nr
		if t.root != nil {
			t.root.red = false
		}
	}
}

func collectKeys(n *rbNode, out []int) []int {
	if n == nil {
		return out
	}
	out = collectKeys(n.left, out)
	out = append(out, n.key)
	return collectKeys(n.right, out)
}

func blackHeight(n *rbNode) int {
	if n == nil {
		return 1
	}
	l := blackHeight(n.left)
	r := blackHeight(n.right)
	clash := n.red && (isRed(n.left) || isRed(n.right))
	if clash || l != r || l < 0 {
		return -1
	}
	if n.red {
		return l
	}
	return l + 1
}

func step(t *rbTree, seed int64, n int) int64 {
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

func summary(t *rbTree, buf []int) string {
	keys := collectKeys(t.root, buf[:0])
	var hash int64
	for _, k := range keys {
		hash = mix(hash, int64(k))
	}
	minKey, maxKey := -1, -1
	if len(keys) > 0 {
		minKey = keys[0]
		maxKey = keys[len(keys)-1]
	}
	hits := 0
	for k := 0; k < 5003; k += 7 {
		if t.has(k) {
			hits++
		}
	}
	sound := blackHeight(t.root) > 0
	return fmt.Sprintf("size=%d hash=%d min=%d max=%d hits=%d sound=%t", len(keys), hash, minKey, maxKey, hits, sound)
}

func main() {
	var t rbTree
	buf := make([]int, 0, 5003)
	seed := step(&t, 1, 30000)
	first := summary(&t, buf)
	step(&t, seed, 30000)
	second := summary(&t, buf)
	fmt.Printf("%s\n%s\n", first, second)
}
