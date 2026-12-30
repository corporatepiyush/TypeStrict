package main

import "fmt"

type point struct {
	x  int64
	y  int64
	id int64
}

func stepRand(s int64) int64 {
	return (s*1103515245 + 12345) % 2147483648
}

func makePoint(i int64) point {
	a := stepRand(i*2 + 1)
	s1 := stepRand(a)
	b := stepRand(s1)
	return point{
		x:  (s1 >> 8) % 100000,
		y:  (b >> 8) % 100000,
		id: i,
	}
}

func squared(p point, x, y int64) int64 {
	dx := p.x - x
	dy := p.y - y
	return dx*dx + dy*dy
}

func mix(h, v int64) int64 {
	return (h*131 + v) % 1000000007
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

type kdNode struct {
	p     point
	left  int32
	right int32
}

type kdTree struct {
	nodes []kdNode
	root  int32
}

func coord(p point, axis int) int64 {
	if axis == 0 {
		return p.x
	}
	return p.y
}

// nthElement partitions pts so that pts[mid] is in its sorted position on axis,
// with pts[:mid] <= pivot and pts[mid+1:] >= pivot. Uses 3-way partitioning.
func nthElement(pts []point, mid, axis int) {
	lo, hi := 0, len(pts)-1
	for lo < hi {
		m := lo + (hi-lo)>>1
		a := coord(pts[lo], axis)
		b := coord(pts[m], axis)
		c := coord(pts[hi], axis)
		var pivot int64
		if a < b {
			if b < c {
				pivot = b
			} else if a < c {
				pivot = c
			} else {
				pivot = a
			}
		} else {
			if a < c {
				pivot = a
			} else if b < c {
				pivot = c
			} else {
				pivot = b
			}
		}
		lt, i, gt := lo, lo, hi
		for i <= gt {
			v := coord(pts[i], axis)
			if v < pivot {
				pts[lt], pts[i] = pts[i], pts[lt]
				lt++
				i++
			} else if v > pivot {
				pts[i], pts[gt] = pts[gt], pts[i]
				gt--
			} else {
				i++
			}
		}
		if mid < lt {
			hi = lt - 1
		} else if mid > gt {
			lo = gt + 1
		} else {
			return
		}
	}
}

func buildKD(pts []point, axis int, out *[]kdNode) int32 {
	n := len(pts)
	if n == 0 {
		return -1
	}
	mid := n >> 1
	if n > 1 {
		nthElement(pts, mid, axis)
	}
	idx := int32(len(*out))
	*out = append(*out, kdNode{p: pts[mid], left: -1, right: -1})
	left := buildKD(pts[:mid], axis^1, out)
	right := buildKD(pts[mid+1:], axis^1, out)
	(*out)[idx].left = left
	(*out)[idx].right = right
	return idx
}

func nearestKD(nodes []kdNode, idx int32, x, y int64, axis int, best int64) int64 {
	if idx < 0 {
		return best
	}
	n := &nodes[idx]
	if d := squared(n.p, x, y); d < best {
		best = d
	}
	var delta int64
	if axis == 0 {
		delta = x - n.p.x
	} else {
		delta = y - n.p.y
	}
	first, second := n.right, n.left
	if delta < 0 {
		first, second = n.left, n.right
	}
	best = nearestKD(nodes, first, x, y, axis^1, best)
	if delta*delta <= best {
		best = nearestKD(nodes, second, x, y, axis^1, best)
	}
	return best
}

type boxResult struct {
	count int64
	ids   int64
}

func insideKD(nodes []kdNode, idx int32, x, y, reach int64, axis int, found *boxResult) {
	if idx < 0 {
		return
	}
	n := &nodes[idx]
	if abs64(n.p.x-x) <= reach && abs64(n.p.y-y) <= reach {
		found.count++
		found.ids += n.p.id
	}
	var centre, here int64
	if axis == 0 {
		centre = x
		here = n.p.x
	} else {
		centre = y
		here = n.p.y
	}
	if centre-reach <= here {
		insideKD(nodes, n.left, x, y, reach, axis^1, found)
	}
	if here <= centre+reach {
		insideKD(nodes, n.right, x, y, reach, axis^1, found)
	}
}

const buffered = 64

type bkdTree struct {
	buffer  []point
	levels  []kdTree
	scratch []point
}

func newBKDTree() bkdTree {
	return bkdTree{
		buffer: make([]point, 0, buffered),
	}
}

func (b *bkdTree) insert(p point) {
	b.buffer = append(b.buffer, p)
	if len(b.buffer) < buffered {
		return
	}
	pts := append(b.scratch[:0], b.buffer...)
	b.buffer = b.buffer[:0]

	for i := 0; ; i++ {
		if i == len(b.levels) {
			nodes := make([]kdNode, 0, len(pts))
			root := buildKD(pts, 0, &nodes)
			b.levels = append(b.levels, kdTree{nodes: nodes, root: root})
			break
		}
		if len(b.levels[i].nodes) == 0 {
			nodes := b.levels[i].nodes[:0]
			if cap(nodes) < len(pts) {
				nodes = make([]kdNode, 0, len(pts))
			}
			root := buildKD(pts, 0, &nodes)
			b.levels[i] = kdTree{nodes: nodes, root: root}
			break
		}
		for _, node := range b.levels[i].nodes {
			pts = append(pts, node.p)
		}
		b.levels[i].nodes = b.levels[i].nodes[:0]
		b.levels[i].root = -1
	}
	b.scratch = pts[:0]
}

func main() {
	b := newBKDTree()
	for i := int64(0); i < 30000; i++ {
		b.insert(makePoint(i))
	}
	var hash int64
	for q := int64(0); q < 300; q++ {
		c := makePoint(q + 1000000)
		x, y := c.x, c.y
		best := int64(9000000000000000)
		for _, p := range b.buffer {
			if d := squared(p, x, y); d < best {
				best = d
			}
		}
		for i := range b.levels {
			if b.levels[i].root >= 0 {
				best = nearestKD(b.levels[i].nodes, b.levels[i].root, x, y, 0, best)
			}
		}
		var box boxResult
		for _, p := range b.buffer {
			if abs64(p.x-x) <= 2000 && abs64(p.y-y) <= 2000 {
				box.count++
				box.ids += p.id
			}
		}
		for i := range b.levels {
			if b.levels[i].root >= 0 {
				insideKD(b.levels[i].nodes, b.levels[i].root, x, y, 2000, 0, &box)
			}
		}
		hash = mix(mix(mix(hash, best%1000000007), box.count), box.ids%1000000007)
	}
	fmt.Printf("30000 %d\n", hash)
}
