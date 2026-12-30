package main

import "fmt"

const (
	numNodes = 20000
	numEdges = 40000
)

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) % 2147483648
}

func pick(seed, r int64) int64 {
	return (seed >> 8) % r
}

type adjGraph [][]int32

func bfsFrom(g adjGraph, start int32, seen []int32, queue []int32) []int32 {
	if seen[start] >= 0 {
		return queue
	}
	head := len(queue)
	seen[start] = 0
	queue = append(queue, start)
	for ; head < len(queue); head++ {
		node := queue[head]
		dist := seen[node] + 1
		for _, to := range g[node] {
			if seen[to] < 0 {
				seen[to] = dist
				queue = append(queue, to)
			}
		}
	}
	return queue
}

func countComponents(g adjGraph) int {
	seen := make([]int32, numNodes)
	for i := range seen {
		seen[i] = -1
	}
	queue := make([]int32, 0, numNodes)
	count := 0
	for i := int32(0); i < numNodes; i++ {
		if seen[i] < 0 {
			count++
			queue = bfsFrom(g, i, seen, queue)
		}
	}
	return count
}

func topoOrder(g adjGraph) []int32 {
	waiting := make([]int32, numNodes)
	for i := 0; i < numNodes; i++ {
		for _, to := range g[i] {
			waiting[to]++
		}
	}
	ready := make([]int32, 0, numNodes)
	for i := int32(0); i < numNodes; i++ {
		if waiting[i] == 0 {
			ready = append(ready, i)
		}
	}
	for head := 0; head < len(ready); head++ {
		for _, to := range g[ready[head]] {
			waiting[to]--
			if waiting[to] == 0 {
				ready = append(ready, to)
			}
		}
	}
	return ready
}

func main() {
	forward := make(adjGraph, numNodes)
	both := make(adjGraph, numNodes)
	seed := int64(19)
	for i := 0; i < numEdges; i++ {
		s1 := nextSeed(seed)
		s2 := nextSeed(s1)
		a := int32(pick(s1, numNodes-1))
		b := a + 1 + int32(pick(s2, 500))
		if b > numNodes-1 {
			b = numNodes - 1
		}
		forward[a] = append(forward[a], b)
		both[a] = append(both[a], b)
		both[b] = append(both[b], a)
		seed = s2
	}

	seen := make([]int32, numNodes)
	for i := range seen {
		seen[i] = -1
	}
	reach := bfsFrom(forward, 0, seen, make([]int32, 0, numNodes))
	var distances int64
	for _, n := range reach {
		distances += int64(seen[n])
	}
	parts := countComponents(both)
	order := topoOrder(forward)
	fmt.Printf("%d %d %d %d\n", len(reach), distances, parts, len(order))
}
