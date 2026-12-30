package main

import "fmt"

const (
	lcgMul  = 1103515245
	lcgAdd  = 12345
	lcgMask = 2147483647
	mixMul  = 131
	mixMod  = 1000000007
)

func lcgStep(s int64) int64 {
	return (s*lcgMul + lcgAdd) & lcgMask
}

func mix(h, v int64) int64 {
	return (h*mixMul + v) % mixMod
}

type Point struct {
	x, y, id int32
}

func makePoint(i int64) Point {
	a := lcgStep(i*2 + 1)
	sa := lcgStep(a)
	b := lcgStep(sa)
	return Point{
		x:  int32((sa >> 8) % 100000),
		y:  int32((b >> 8) % 100000),
		id: int32(i),
	}
}

type kdNode struct {
	x, y, id    int32
	left, right int32
}

type KDTree struct {
	nodes []kdNode
	root  int32
}

func quickselectX(pts []Point, k int) {
	lo, hi := 0, len(pts)-1
	for lo < hi {
		mid := lo + (hi-lo)>>1
		if pts[mid].x < pts[lo].x {
			pts[lo], pts[mid] = pts[mid], pts[lo]
		}
		if pts[hi].x < pts[lo].x {
			pts[lo], pts[hi] = pts[hi], pts[lo]
		}
		if pts[hi].x < pts[mid].x {
			pts[mid], pts[hi] = pts[hi], pts[mid]
		}
		pts[lo], pts[mid] = pts[mid], pts[lo]
		pv := pts[lo].x
		l, r := lo-1, hi+1
		for {
			l++
			for pts[l].x < pv {
				l++
			}
			r--
			for pts[r].x > pv {
				r--
			}
			if l >= r {
				break
			}
			pts[l], pts[r] = pts[r], pts[l]
		}
		if k <= r {
			hi = r
		} else {
			lo = r + 1
		}
	}
}

func quickselectY(pts []Point, k int) {
	lo, hi := 0, len(pts)-1
	for lo < hi {
		mid := lo + (hi-lo)>>1
		if pts[mid].y < pts[lo].y {
			pts[lo], pts[mid] = pts[mid], pts[lo]
		}
		if pts[hi].y < pts[lo].y {
			pts[lo], pts[hi] = pts[hi], pts[lo]
		}
		if pts[hi].y < pts[mid].y {
			pts[mid], pts[hi] = pts[hi], pts[mid]
		}
		pts[lo], pts[mid] = pts[mid], pts[lo]
		pv := pts[lo].y
		l, r := lo-1, hi+1
		for {
			l++
			for pts[l].y < pv {
				l++
			}
			r--
			for pts[r].y > pv {
				r--
			}
			if l >= r {
				break
			}
			pts[l], pts[r] = pts[r], pts[l]
		}
		if k <= r {
			hi = r
		} else {
			lo = r + 1
		}
	}
}

func (t *KDTree) build(pts []Point, axis int) int32 {
	n := len(pts)
	if n == 0 {
		return 0
	}
	mid := n >> 1
	if n > 1 {
		if axis == 0 {
			quickselectX(pts, mid)
		} else {
			quickselectY(pts, mid)
		}
	}
	p := pts[mid]
	idx := int32(len(t.nodes))
	t.nodes = append(t.nodes, kdNode{x: p.x, y: p.y, id: p.id})
	nextAxis := axis ^ 1
	left := t.build(pts[:mid], nextAxis)
	right := t.build(pts[mid+1:], nextAxis)
	t.nodes[idx].left = left
	t.nodes[idx].right = right
	return idx
}

func (t *KDTree) nearest(u int32, x, y int32, axis int, best int64) int64 {
	n := t.nodes[u]
	dx := int64(n.x - x)
	dy := int64(n.y - y)
	if d := dx*dx + dy*dy; d < best {
		best = d
	}
	var delta int64
	if axis == 0 {
		delta = int64(x - n.x)
	} else {
		delta = int64(y - n.y)
	}
	first, second := n.right, n.left
	if delta < 0 {
		first, second = n.left, n.right
	}
	nextAxis := axis ^ 1
	if first != 0 {
		best = t.nearest(first, x, y, nextAxis, best)
	}
	if second != 0 && delta*delta < best {
		best = t.nearest(second, x, y, nextAxis, best)
	}
	return best
}

func (t *KDTree) inside(u int32, x, y, reach int32, axis int, count, ids *int64) {
	n := t.nodes[u]
	dx := n.x - x
	if dx < 0 {
		dx = -dx
	}
	dy := n.y - y
	if dy < 0 {
		dy = -dy
	}
	if dx <= reach && dy <= reach {
		*count++
		*ids += int64(n.id)
	}
	var centre, here int32
	if axis == 0 {
		centre, here = x, n.x
	} else {
		centre, here = y, n.y
	}
	nextAxis := axis ^ 1
	if n.left != 0 && centre-reach <= here {
		t.inside(n.left, x, y, reach, nextAxis, count, ids)
	}
	if n.right != 0 && here <= centre+reach {
		t.inside(n.right, x, y, reach, nextAxis, count, ids)
	}
}

func main() {
	const numPoints = 30000
	pts := make([]Point, numPoints)
	for i := int64(0); i < numPoints; i++ {
		pts[i] = makePoint(i)
	}
	t := KDTree{nodes: make([]kdNode, 1, numPoints+1)}
	t.root = t.build(pts, 0)

	var hash int64
	for q := int64(0); q < 300; q++ {
		c := makePoint(q + 1000000)
		best := t.nearest(t.root, c.x, c.y, 0, 9000000000000000)
		var count, ids int64
		t.inside(t.root, c.x, c.y, 2000, 0, &count, &ids)
		hash = mix(mix(mix(hash, best%mixMod), count), ids%mixMod)
	}
	fmt.Printf("%d %d\n", numPoints, hash)
}
