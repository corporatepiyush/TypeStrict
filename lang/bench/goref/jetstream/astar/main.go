package main

import "fmt"

const (
	side        = 500
	cellsInGrid = side * side
	infCost     = 1000000000
)

type astarSolver struct {
	cost [cellsInGrid]int32 // -1 = wall or done, infCost = unvisited, >=0 = best g
	heap []uint64
}

func (s *astarSolver) push(val uint64) {
	h := append(s.heap, val)
	i := uint(len(h) - 1)
	for i > 0 {
		p := (i - 1) >> 1
		if h[p] <= val {
			break
		}
		h[i] = h[p]
		i = p
	}
	h[i] = val
	s.heap = h
}

func (s *astarSolver) pop() {
	h := s.heap
	n := uint(len(h) - 1)
	last := h[n]
	h = h[:n]
	if n > 0 {
		i := uint(0)
		for {
			l := i*2 + 1
			if l >= n {
				break
			}
			m := l
			if r := l + 1; r < n && h[r] < h[l] {
				m = r
			}
			if last <= h[m] {
				break
			}
			h[i] = h[m]
			i = m
		}
		h[i] = last
	}
	s.heap = h
}

func (s *astarSolver) solve(seed uint64) (int32, int) {
	cost := &s.cost

	for i := 0; i < cellsInGrid; i++ {
		seed = (seed*1103515245 + 12345) & 0x7fffffff
		if (seed>>16)%100 < 28 {
			cost[i] = -1
		} else {
			cost[i] = infCost
		}
	}
	cost[0] = 0
	cost[cellsInGrid-1] = infCost

	s.heap = s.heap[:0]
	s.push(uint64(998) << 20)

	expanded := 0
	for len(s.heap) > 0 {
		c := int(s.heap[0] & 0xfffff)
		if c == cellsInGrid-1 {
			break
		}
		s.pop()
		g := cost[c]
		if g < 0 {
			continue
		}
		cost[c] = -1
		expanded++

		y := c / side
		x := c - y*side
		ng := g + 1
		est := 998 - x - y

		if x > 0 {
			d := c - 1
			if ng < cost[d] {
				cost[d] = ng
				s.push(uint64(ng+int32(est+1))<<20 | uint64(d))
			}
		}
		if x < side-1 {
			d := c + 1
			if ng < cost[d] {
				cost[d] = ng
				s.push(uint64(ng+int32(est-1))<<20 | uint64(d))
			}
		}
		if y > 0 {
			d := c - side
			if ng < cost[d] {
				cost[d] = ng
				s.push(uint64(ng+int32(est+1))<<20 | uint64(d))
			}
		}
		if y < side-1 {
			d := c + side
			if ng < cost[d] {
				cost[d] = ng
				s.push(uint64(ng+int32(est-1))<<20 | uint64(d))
			}
		}
	}
	return cost[cellsInGrid-1], expanded
}

func main() {
	var solver astarSolver
	solver.heap = make([]uint64, 0, 16384)
	c1, e1 := solver.solve(1)
	c2, e2 := solver.solve(7)
	c3, e3 := solver.solve(11)
	fmt.Printf("%d %d %d %d %d %d\n", c1, e1, c2, e2, c3, e3)
}
