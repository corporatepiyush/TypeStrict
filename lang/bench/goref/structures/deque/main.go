package main

import "fmt"

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) % 2147483648
}

func mix(h, v int64) int64 {
	return (h*131 + v) % 1000000007
}

type deque struct {
	ring []int64
	head int
	size int
}

func newDeque() deque {
	return deque{ring: make([]int64, 16)}
}

func (q *deque) grow() {
	bigger := make([]int64, len(q.ring)*2)
	n := copy(bigger, q.ring[q.head:])
	copy(bigger[n:], q.ring[:q.head])
	q.ring = bigger
	q.head = 0
}

func (q *deque) pushBack(x int64) {
	if q.size == len(q.ring) {
		q.grow()
	}
	at := (q.head + q.size) & (len(q.ring) - 1)
	q.ring[at] = x
	q.size++
}

func (q *deque) pushFront(x int64) {
	if q.size == len(q.ring) {
		q.grow()
	}
	at := (q.head - 1) & (len(q.ring) - 1)
	q.ring[at] = x
	q.head = at
	q.size++
}

func (q *deque) popBack() {
	if q.size > 0 {
		q.size--
	}
}

func (q *deque) popFront() {
	if q.size > 0 {
		q.head = (q.head + 1) & (len(q.ring) - 1)
		q.size--
	}
}

func (q *deque) front() int64 {
	if q.size == 0 {
		return -1
	}
	return q.ring[q.head]
}

func (q *deque) back() int64 {
	if q.size == 0 {
		return -1
	}
	return q.ring[(q.head+q.size-1)&(len(q.ring)-1)]
}

func main() {
	q := newDeque()
	seed := int64(2)
	var seen int64
	for i := int64(0); i < 1000000; i++ {
		seed = nextSeed(seed)
		what := (seed >> 8) % 7
		if what <= 1 {
			q.pushBack(i)
		} else if what <= 3 {
			q.pushFront(i)
		} else if what == 4 {
			q.popBack()
		} else if what == 5 {
			q.popFront()
		}
		seen = mix(mix(seen, q.front()), q.back())
	}
	fmt.Printf("%d %d\n", q.size, seen)
}
