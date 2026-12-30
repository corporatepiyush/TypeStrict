package main

import "fmt"

type node struct {
	key   int
	left  *node
	right *node
}

func split(t *node, pivot int) (smaller, larger *node) {
	var leftDummy, rightDummy node
	leftTail := &leftDummy
	rightTail := &rightDummy

	for t != nil {
		if t.key <= pivot {
			r := t.right
			if r == nil {
				leftTail.right = t
				rightTail.left = nil
				return leftDummy.right, rightDummy.left
			}
			if r.key <= pivot {
				t.right = r.left
				r.left = t
				leftTail.right = r
				leftTail = r
				t = r.right
			} else {
				leftTail.right = t
				leftTail = t
				rightTail.left = r
				rightTail = r
				t = r.left
			}
		} else {
			l := t.left
			if l == nil {
				leftTail.right = nil
				rightTail.left = t
				return leftDummy.right, rightDummy.left
			}
			if l.key <= pivot {
				leftTail.right = l
				leftTail = l
				rightTail.left = t
				rightTail = t
				t = l.right
			} else {
				t.left = l.right
				l.right = t
				rightTail.left = l
				rightTail = l
				t = l.left
			}
		}
	}
	leftTail.right = nil
	rightTail.left = nil
	return leftDummy.right, rightDummy.left
}

func insert(t *node, key int) *node {
	smaller, larger := split(t, key)
	return &node{key: key, left: smaller, right: larger}
}

func largest(t *node, otherwise int) int {
	for t != nil {
		otherwise = t.key
		t = t.right
	}
	return otherwise
}

func popLargest(t *node) (rest, max *node) {
	var prev *node
	cur := t
	for cur.right != nil {
		prev = cur
		cur = cur.right
	}
	if prev == nil {
		return cur.left, cur
	}
	prev.right = cur.left
	return t, cur
}

func join(a, b *node) *node {
	if a == nil {
		return b
	}
	rest, max := popLargest(a)
	max.left = rest
	max.right = b
	return max
}

func remove(t *node, key int) *node {
	smaller, larger := split(t, key)
	if smaller == nil {
		return larger
	}
	rest, max := popLargest(smaller)
	if max.key == key {
		return join(rest, larger)
	}
	max.left = rest
	max.right = larger
	return max
}

func sum(t *node) int {
	if t == nil {
		return 0
	}
	return sum(t.left) + t.key + sum(t.right)
}

func main() {
	var t *node
	var seed int64 = 42
	for i := 0; i < 8000; i++ {
		seed = (seed*1103515245 + 12345) & 0x7fffffff
		t = insert(t, int(seed%1000003))
	}
	for i := 0; i < 200000; i++ {
		big := largest(t, 0)
		seed = (seed*1103515245 + 12345) & 0x7fffffff
		t = remove(insert(t, int(seed%1000003)), big)
	}
	fmt.Println(sum(t))
}
