package main

import "fmt"

const (
	lcgMul  = 1103515245
	lcgAdd  = 12345
	lcgMask = 2147483647
	mixMul  = 131
	mixMod  = 1000000007
)

func nextSeed(s int64) int64 {
	return (s*lcgMul + lcgAdd) & lcgMask
}

func pick(s, r int64) int64 {
	return (s >> 8) % r
}

func mix(h, v int64) int64 {
	return (h*mixMul + v) % mixMod
}

type ivNode struct {
	start  int32
	end    int32
	reach  int32
	height int32
	left   int32
	right  int32
}

type IntervalTree struct {
	nodes []ivNode
	root  int32
}

func newIntervalTree(capHint int) IntervalTree {
	nodes := make([]ivNode, 1, capHint+1)
	nodes[0] = ivNode{height: 0, reach: -1} // sentinel leaf
	return IntervalTree{nodes: nodes}
}

func (t *IntervalTree) update(u int32) {
	n := &t.nodes[u]
	l := &t.nodes[n.left]
	r := &t.nodes[n.right]
	if l.height > r.height {
		n.height = l.height + 1
	} else {
		n.height = r.height + 1
	}
	rch := n.end
	if l.reach > rch {
		rch = l.reach
	}
	if r.reach > rch {
		rch = r.reach
	}
	n.reach = rch
}

func (t *IntervalTree) rotateRight(u int32) int32 {
	l := t.nodes[u].left
	if t.nodes[t.nodes[l].right].height <= t.nodes[t.nodes[l].left].height {
		t.nodes[u].left = t.nodes[l].right
		t.nodes[l].right = u
		t.update(u)
		t.update(l)
		return l
	}
	m := t.nodes[l].right
	t.nodes[l].right = t.nodes[m].left
	t.nodes[u].left = t.nodes[m].right
	t.nodes[m].left = l
	t.nodes[m].right = u
	t.update(l)
	t.update(u)
	t.update(m)
	return m
}

func (t *IntervalTree) rotateLeft(u int32) int32 {
	r := t.nodes[u].right
	if t.nodes[t.nodes[r].left].height <= t.nodes[t.nodes[r].right].height {
		t.nodes[u].right = t.nodes[r].left
		t.nodes[r].left = u
		t.update(u)
		t.update(r)
		return r
	}
	m := t.nodes[r].left
	t.nodes[r].left = t.nodes[m].right
	t.nodes[u].right = t.nodes[m].left
	t.nodes[m].left = u
	t.nodes[m].right = r
	t.update(u)
	t.update(r)
	t.update(m)
	return m
}

func (t *IntervalTree) balance(u int32) int32 {
	hl := t.nodes[t.nodes[u].left].height
	hr := t.nodes[t.nodes[u].right].height
	if hr+1 < hl {
		return t.rotateRight(u)
	}
	if hl+1 < hr {
		return t.rotateLeft(u)
	}
	t.update(u)
	return u
}

func (t *IntervalTree) Insert(start, end int32) {
	id := int32(len(t.nodes))
	t.nodes = append(t.nodes, ivNode{
		start:  start,
		end:    end,
		reach:  end,
		height: 1,
	})
	if t.root == 0 {
		t.root = id
		return
	}
	var path [64]int32
	var dir [64]bool // true = went left
	depth := 0
	u := t.root
	for {
		path[depth] = u
		if start < t.nodes[u].start {
			dir[depth] = true
			depth++
			if t.nodes[u].left == 0 {
				break
			}
			u = t.nodes[u].left
		} else {
			dir[depth] = false
			depth++
			if t.nodes[u].right == 0 {
				break
			}
			u = t.nodes[u].right
		}
	}
	child := id
	for i := depth - 1; i >= 0; i-- {
		p := path[i]
		if dir[i] {
			t.nodes[p].left = child
		} else {
			t.nodes[p].right = child
		}
		child = t.balance(p)
	}
	t.root = child
}

func (t *IntervalTree) search(u, from, to int32, count, starts *int64) {
	n := t.nodes[u]
	if n.reach < from {
		return
	}
	if n.left != 0 && t.nodes[n.left].reach >= from {
		t.search(n.left, from, to, count, starts)
	}
	if n.start <= to && from <= n.end {
		*count++
		*starts += int64(n.start)
	}
	if n.right != 0 && to >= n.start && t.nodes[n.right].reach >= from {
		t.search(n.right, from, to, count, starts)
	}
}

func main() {
	t := newIntervalTree(30000)
	var seed int64 = 41
	for i := 0; i < 30000; i++ {
		a := nextSeed(seed)
		b := nextSeed(a)
		from := int32(pick(a, 1000000))
		t.Insert(from, from+int32(pick(b, 200)))
		seed = b
	}
	var hash int64
	for i := int64(0); i < 5000; i++ {
		from := int32((i * 7919) % 1000000)
		var count, starts int64
		if t.root != 0 {
			t.search(t.root, from, from+100, &count, &starts)
		}
		hash = mix(mix(hash, count), starts%1000003)
	}
	root := t.nodes[t.root]
	fmt.Printf("%t %d %d\n", root.height < 22, root.reach, hash)
}
