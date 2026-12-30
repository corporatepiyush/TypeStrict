package main

import "fmt"

const (
	lcgMul = 1103515245
	lcgAdd = 12345
	lcgMod = 1<<31 - 1
	mixMod = 1000000007
	most   = 16
	least  = 6
	maxInf = int64(9000000000000000)
)

func nextSeed(s int64) int64 {
	return (s*lcgMul + lcgAdd) & lcgMod
}

func mix(h, v int64) int64 {
	return (h*131 + v) % mixMod
}

type point struct {
	x  int
	y  int
	id int
}

func makePoint(i int) point {
	a := nextSeed(int64(i)*2 + 1)
	a1 := nextSeed(a)
	b := nextSeed(a1)
	return point{
		x:  int((a1 >> 8) % 100000),
		y:  int((b >> 8) % 100000),
		id: i,
	}
}

func squared(p point, x, y int) int64 {
	dx := int64(p.x - x)
	dy := int64(p.y - y)
	return dx*dx + dy*dy
}

type rect struct {
	x0, y0, x1, y1 int
}

var nothing = rect{x0: 1000000, y0: 1000000, x1: -1000000, y1: -1000000}

func dot(p point) rect {
	return rect{x0: p.x, y0: p.y, x1: p.x, y1: p.y}
}

func unionRect(a, b rect) rect {
	if b.x0 < a.x0 {
		a.x0 = b.x0
	}
	if b.y0 < a.y0 {
		a.y0 = b.y0
	}
	if b.x1 > a.x1 {
		a.x1 = b.x1
	}
	if b.y1 > a.y1 {
		a.y1 = b.y1
	}
	return a
}

func area(r rect) int64 {
	dx := r.x1 - r.x0
	if dx <= 0 {
		return 0
	}
	dy := r.y1 - r.y0
	if dy <= 0 {
		return 0
	}
	return int64(dx) * int64(dy)
}

func margin(r rect) int64 {
	return int64(r.x1-r.x0) + int64(r.y1-r.y0)
}

func overlap(a, b rect) int64 {
	x0 := a.x0
	if b.x0 > x0 {
		x0 = b.x0
	}
	x1 := a.x1
	if b.x1 < x1 {
		x1 = b.x1
	}
	if x1 <= x0 {
		return 0
	}
	y0 := a.y0
	if b.y0 > y0 {
		y0 = b.y0
	}
	y1 := a.y1
	if b.y1 < y1 {
		y1 = b.y1
	}
	if y1 <= y0 {
		return 0
	}
	return int64(x1-x0) * int64(y1-y0)
}

type rsNode struct {
	box    rect
	isLeaf bool
	n      int
	points [most + 1]point
	kids   [most + 1]*rsNode
}

func boundPoints(ps []point) rect {
	r := nothing
	for _, p := range ps {
		if p.x < r.x0 {
			r.x0 = p.x
		}
		if p.y < r.y0 {
			r.y0 = p.y
		}
		if p.x > r.x1 {
			r.x1 = p.x
		}
		if p.y > r.y1 {
			r.y1 = p.y
		}
	}
	return r
}

func boundNodes(ns []*rsNode) rect {
	r := nothing
	for _, n := range ns {
		r = unionRect(r, n.box)
	}
	return r
}

func chooseChild(kids []*rsNode, p point, leaves bool) int {
	bestAt := 0
	bestOv := maxInf
	var bestGrown, bestSize int64
	dp := dot(p)
	for i, k := range kids {
		was := k.box
		grown := unionRect(was, dp)
		var ov int64
		if leaves {
			for j, other := range kids {
				if j != i {
					ob := other.box
					ov += overlap(grown, ob) - overlap(was, ob)
				}
			}
		}
		gr := area(grown) - area(was)
		sz := area(was)
		if ov < bestOv || (ov == bestOv && (gr < bestGrown || (gr == bestGrown && sz < bestSize))) {
			bestAt = i
			bestOv = ov
			bestGrown = gr
			bestSize = sz
		}
	}
	return bestAt
}

func sortAxis(boxes *[most + 1]rect, axis int) (order [most + 1]int, sorted [most + 1]rect) {
	var keys [most + 1]int
	for i := 0; i < most+1; i++ {
		order[i] = i
		if axis == 0 {
			keys[i] = boxes[i].x0 + boxes[i].x1
		} else {
			keys[i] = boxes[i].y0 + boxes[i].y1
		}
	}
	// Stable insertion sort preserves tie-break by original index.
	for i := 1; i < most+1; i++ {
		idx := order[i]
		key := keys[idx]
		j := i - 1
		for j >= 0 && keys[order[j]] > key {
			order[j+1] = order[j]
			j--
		}
		order[j+1] = idx
	}
	for i := 0; i < most+1; i++ {
		sorted[i] = boxes[order[i]]
	}
	return order, sorted
}

func evalAxis(sorted *[most + 1]rect) (totalMargin int64, cut int) {
	var pref [most + 2]rect
	var suff [most + 2]rect
	pref[0] = nothing
	for i := 0; i < most+1; i++ {
		pref[i+1] = unionRect(pref[i], sorted[i])
	}
	suff[most+1] = nothing
	for i := most; i >= 0; i-- {
		suff[i] = unionRect(sorted[i], suff[i+1])
	}

	bestCut := least
	bestOv := maxInf
	bestSize := maxInf
	for k := least; k <= most+1-least; k++ {
		a := pref[k]
		b := suff[k]
		totalMargin += margin(a) + margin(b)
		ov := overlap(a, b)
		sz := area(a) + area(b)
		if ov < bestOv || (ov == bestOv && sz < bestSize) {
			bestCut = k
			bestOv = ov
			bestSize = sz
		}
	}
	return totalMargin, bestCut
}

func splitBoxes(boxes *[most + 1]rect) (order [most + 1]int, cut int) {
	orderX, sortedX := sortAxis(boxes, 0)
	orderY, sortedY := sortAxis(boxes, 1)
	marginX, cutX := evalAxis(&sortedX)
	marginY, cutY := evalAxis(&sortedY)
	if marginX <= marginY {
		return orderX, cutX
	}
	return orderY, cutY
}

func insertAt(n *rsNode, p point) *rsNode {
	if n.isLeaf {
		n.points[n.n] = p
		n.n++
		if n.n <= most {
			n.box = unionRect(n.box, dot(p))
			return nil
		}
		var boxes [most + 1]rect
		for i := 0; i < most+1; i++ {
			boxes[i] = dot(n.points[i])
		}
		order, cut := splitBoxes(&boxes)
		orig := n.points
		sib := &rsNode{isLeaf: true, n: most + 1 - cut}
		for i := 0; i < cut; i++ {
			n.points[i] = orig[order[i]]
		}
		n.n = cut
		n.box = boundPoints(n.points[:n.n])
		for i := 0; i < sib.n; i++ {
			sib.points[i] = orig[order[cut+i]]
		}
		sib.box = boundPoints(sib.points[:sib.n])
		return sib
	}

	leaves := n.kids[0].isLeaf
	at := chooseChild(n.kids[:n.n], p, leaves)
	sib := insertAt(n.kids[at], p)
	if sib == nil {
		n.box = unionRect(n.box, dot(p))
		return nil
	}
	copy(n.kids[at+2:n.n+1], n.kids[at+1:n.n])
	n.kids[at+1] = sib
	n.n++
	if n.n <= most {
		n.box = unionRect(n.box, dot(p))
		return nil
	}

	var boxes [most + 1]rect
	for i := 0; i < most+1; i++ {
		boxes[i] = n.kids[i].box
	}
	order, cut := splitBoxes(&boxes)
	orig := n.kids
	newSib := &rsNode{isLeaf: false, n: most + 1 - cut}
	for i := 0; i < cut; i++ {
		n.kids[i] = orig[order[i]]
	}
	for i := cut; i < most+1; i++ {
		n.kids[i] = nil
	}
	n.n = cut
	n.box = boundNodes(n.kids[:n.n])
	for i := 0; i < newSib.n; i++ {
		newSib.kids[i] = orig[order[cut+i]]
	}
	newSib.box = boundNodes(newSib.kids[:newSib.n])
	return newSib
}

func insert(root *rsNode, p point) *rsNode {
	sib := insertAt(root, p)
	if sib == nil {
		return root
	}
	nr := &rsNode{
		box:    unionRect(root.box, sib.box),
		isLeaf: false,
		n:      2,
	}
	nr.kids[0] = root
	nr.kids[1] = sib
	return nr
}

func nearDist(r rect, x, y int) int64 {
	dx := 0
	if x < r.x0 {
		dx = r.x0 - x
	} else if x > r.x1 {
		dx = x - r.x1
	}
	dy := 0
	if y < r.y0 {
		dy = r.y0 - y
	} else if y > r.y1 {
		dy = y - r.y1
	}
	return int64(dx)*int64(dx) + int64(dy)*int64(dy)
}

func nearest(n *rsNode, x, y int, best int64) int64 {
	if nearDist(n.box, x, y) >= best {
		return best
	}
	if n.isLeaf {
		for i := 0; i < n.n; i++ {
			if d := squared(n.points[i], x, y); d < best {
				best = d
			}
		}
		return best
	}
	for i := 0; i < n.n; i++ {
		best = nearest(n.kids[i], x, y, best)
	}
	return best
}

func inside(n *rsNode, q rect, count int, ids int64) (int, int64) {
	r := n.box
	if r.x1 < q.x0 || q.x1 < r.x0 || r.y1 < q.y0 || q.y1 < r.y0 {
		return count, ids
	}
	if n.isLeaf {
		for i := 0; i < n.n; i++ {
			p := n.points[i]
			if q.x0 <= p.x && p.x <= q.x1 && q.y0 <= p.y && p.y <= q.y1 {
				count++
				ids += int64(p.id)
			}
		}
		return count, ids
	}
	for i := 0; i < n.n; i++ {
		count, ids = inside(n.kids[i], q, count, ids)
	}
	return count, ids
}

func main() {
	root := &rsNode{box: nothing, isLeaf: true}
	for i := 0; i < 10000; i++ {
		root = insert(root, makePoint(i))
	}

	var hash int64
	for q := 0; q < 300; q++ {
		c := makePoint(q + 1000000)
		best := nearest(root, c.x, c.y, maxInf)
		cnt, ids := inside(root, rect{x0: c.x - 2000, y0: c.y - 2000, x1: c.x + 2000, y1: c.y + 2000}, 0, 0)
		hash = mix(mix(mix(hash, best%mixMod), int64(cnt)), ids%mixMod)
	}
	fmt.Printf("10000 %d\n", hash)
}
