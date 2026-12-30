package main

import "fmt"

const count = 1000000

func quicksort(a []int) {
	for len(a) > 1 {
		hi := len(a) - 1
		m := hi >> 1
		a[m], a[hi] = a[hi], a[m]
		p := a[hi]
		st := 0
		for i := 0; i < hi; i++ {
			if a[i] < p {
				a[i], a[st] = a[st], a[i]
				st++
			}
		}
		a[st], a[hi] = a[hi], a[st]
		if st < hi-st {
			quicksort(a[:st])
			a = a[st+1:]
		} else {
			quicksort(a[st+1:])
			a = a[:st]
		}
	}
}

func sift(a []int, start int) {
	n := uint(len(a))
	i := uint(start)
	v := a[i]
	for {
		l := 2*i + 1
		if l >= n {
			break
		}
		b := l
		if r := l + 1; r < n && a[l] < a[r] {
			b = r
		}
		if !(v < a[b]) {
			break
		}
		a[i] = a[b]
		i = b
	}
	a[i] = v
}

func heapsort(a []int) {
	n := len(a)
	for i := n >> 1; i >= 0; i-- {
		sift(a, i)
	}
	for e := n - 1; e > 0; e-- {
		a[0], a[e] = a[e], a[0]
		sift(a[:e], 0)
	}
}

func main() {
	a := make([]int, count)
	var seed int64 = 42
	for i := 0; i < count; i++ {
		seed = (seed*1103515245 + 12345) & 0x7fffffff
		a[i] = int(seed)
	}
	c := make([]int, count)
	copy(c, a)

	quicksort(a)
	heapsort(c)

	fmt.Printf("%d %d %d | %d %d %d\n", a[0], a[500000], a[999999], c[0], c[500000], c[999999])
}
