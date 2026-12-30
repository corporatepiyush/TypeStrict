package main

import "fmt"

const (
	numNodes = 50000
	numEdges = 300000
	prRounds = 20
)

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) % 2147483648
}

func pick(seed, r int64) int64 {
	return (seed >> 8) % r
}

type csrGraph struct {
	start  []int32
	target []int32
}

func buildCSR(from, to []int32) csrGraph {
	degree := make([]int32, numNodes)
	for i := 0; i < numEdges; i++ {
		degree[from[i]]++
	}
	start := make([]int32, numNodes+1)
	for i := 0; i < numNodes; i++ {
		start[i+1] = start[i] + degree[i]
	}
	cursor := make([]int32, numNodes)
	copy(cursor, start[:numNodes])
	target := make([]int32, numEdges)
	for i := 0; i < numEdges; i++ {
		s := from[i]
		slot := cursor[s]
		cursor[s] = slot + 1
		target[slot] = to[i]
	}
	return csrGraph{start: start, target: target}
}

func bfs(g csrGraph) (int, int64) {
	seen := make([]int32, numNodes)
	for i := range seen {
		seen[i] = -1
	}
	seen[0] = 0
	queue := make([]int32, 0, numNodes)
	queue = append(queue, 0)
	for head := 0; head < len(queue); head++ {
		node := queue[head]
		dist := seen[node] + 1
		a, b := g.start[node], g.start[node+1]
		for i := a; i < b; i++ {
			dst := g.target[i]
			if seen[dst] < 0 {
				seen[dst] = dist
				queue = append(queue, dst)
			}
		}
	}
	var distances int64
	for _, x := range queue {
		distances += int64(seen[x])
	}
	return len(queue), distances
}

func pageRank(g csrGraph, rounds int) []float64 {
	r := make([]float64, numNodes)
	out := make([]float64, numNodes)
	initVal := 1.0 / float64(numNodes)
	for i := range r {
		r[i] = initVal
	}
	base := 0.15 / float64(numNodes)
	for round := 0; round < rounds; round++ {
		for i := range out {
			out[i] = base
		}
		for node := 0; node < numNodes; node++ {
			a, b := g.start[node], g.start[node+1]
			if a < b {
				share := 0.85 * r[node] / float64(b-a)
				for i := a; i < b; i++ {
					out[g.target[i]] += share
				}
			}
		}
		r, out = out, r
	}
	return r
}

func main() {
	from := make([]int32, numEdges)
	to := make([]int32, numEdges)
	seed := int64(23)
	for i := 0; i < numEdges; i++ {
		a := nextSeed(seed)
		b := nextSeed(a)
		from[i] = int32(pick(a, numNodes))
		to[i] = int32(pick(b, numNodes))
		seed = b
	}

	g := buildCSR(from, to)
	reached, distances := bfs(g)
	r := pageRank(g, prRounds)
	top := 0.0
	sum := 0.0
	for _, x := range r {
		if x > top {
			top = x
		}
		sum += x
	}
	fmt.Printf("%d %d %.9f %.6f\n", reached, distances, top, sum)
}
