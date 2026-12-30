package main

import (
	"fmt"
	"sort"
)

const (
	nodes     = 120
	layerSize = 20
	span      = 100
	maxHops   = 8
)

type edge struct {
	from   int
	to     int
	weight int
}

type perturbSummary struct {
	p          int
	edgeCount  int
	reachCount int
	cycleNodes int
	hopPairs   int
	minHopSum  int
	weightSum  int
}

func buildBaseEdges() []edge {
	edges := make([]edge, 0, 260)
	for u := 0; u < nodes-layerSize; u++ {
		v := u + layerSize
		edges = append(edges, edge{from: u, to: v, weight: 1 + ((u*7 + v*3) % 17)})
	}
	for u := 0; u < nodes-layerSize; u++ {
		layer := u / layerSize
		slot := u % layerSize
		if (layer+slot)%4 != 0 {
			v := (layer+1)*layerSize + ((slot + 1 + (layer % 3)) % layerSize)
			edges = append(edges, edge{from: u, to: v, weight: 2 + ((u*11 + v*5) % 19)})
		}
	}
	for u := 0; u < nodes-layerSize*2; u += 2 {
		layer := u / layerSize
		slot := u % layerSize
		v := (layer+2)*layerSize + ((slot + 3) % layerSize)
		edges = append(edges, edge{from: u, to: v, weight: 3 + ((u*13 + v*7) % 19)})
	}
	for u := 0; u < nodes; u++ {
		layer := u / layerSize
		slot := u % layerSize
		if layer%2 == 1 && slot%5 < 3 {
			groupBase := (slot / 5) * 5
			nextSlot := groupBase + ((slot%5)+1)%3
			v := layer*layerSize + nextSlot
			edges = append(edges, edge{from: u, to: v, weight: 3 + ((u*5 + v*2) % 11)})
		}
	}
	return edges
}

func perturbEdges(dst []edge, base []edge, p int) []edge {
	dst = dst[:0]
	for idx, e := range base {
		w := 1 + ((e.weight + p*3 + idx) % 23)
		to := e.to
		if idx%19 == p%19 {
			to = (to + 1 + p) % nodes
		}
		dst = append(dst, edge{from: e.from, to: to, weight: w})
	}
	for k := 0; k < 6; k++ {
		from := (p*17 + k*23) % span
		to := from + layerSize + ((p + k) % 3)
		if to >= nodes {
			to = nodes - 1
		}
		dst = append(dst, edge{from: from, to: to, weight: 4 + ((p*7 + k*5) % 13)})
	}
	return dst
}

type workBufs struct {
	edges     []edge
	adj       [nodes][]int
	reachSeen [nodes * nodes]uint8
	hopSeen   [(maxHops + 1) * nodes * nodes]uint8
	minHops   [nodes * nodes]uint8
	fresh     []int
	nextFresh []int
	freshHops []int
	nextHops  []int
}

func analyzePerturbation(wb *workBufs, base []edge, p int) perturbSummary {
	wb.edges = perturbEdges(wb.edges, base, p)
	for i := 0; i < nodes; i++ {
		wb.adj[i] = wb.adj[i][:0]
	}
	weightSum := 0
	for _, e := range wb.edges {
		weightSum += e.weight
		wb.adj[e.from] = append(wb.adj[e.from], e.to)
	}

	// 1. Transitive closure via semi-naive fixpoint.
	clear(wb.reachSeen[:])
	wb.fresh = wb.fresh[:0]
	reachCount := 0
	cycleNodes := 0
	for _, e := range wb.edges {
		k := e.from*nodes + e.to
		if wb.reachSeen[k] == 0 {
			wb.reachSeen[k] = 1
			wb.fresh = append(wb.fresh, k)
			reachCount++
			if e.from == e.to {
				cycleNodes++
			}
		}
	}
	for len(wb.fresh) > 0 {
		wb.nextFresh = wb.nextFresh[:0]
		for _, k := range wb.fresh {
			u := k / nodes
			mid := k % nodes
			baseOff := u * nodes
			for _, to := range wb.adj[mid] {
				nk := baseOff + to
				if wb.reachSeen[nk] == 0 {
					wb.reachSeen[nk] = 1
					wb.nextFresh = append(wb.nextFresh, nk)
					reachCount++
					if u == to {
						cycleNodes++
					}
				}
			}
		}
		wb.fresh, wb.nextFresh = wb.nextFresh, wb.fresh
	}

	// 2. Bounded shortest-hop reachability (1..maxHops) via semi-naive fixpoint.
	const stride = nodes * nodes
	clear(wb.hopSeen[:])
	clear(wb.minHops[:])
	wb.freshHops = wb.freshHops[:0]
	for _, e := range wb.edges {
		baseK := e.from*nodes + e.to
		hk := stride + baseK
		if wb.hopSeen[hk] == 0 {
			wb.hopSeen[hk] = 1
			wb.freshHops = append(wb.freshHops, hk)
			if wb.minHops[baseK] == 0 {
				wb.minHops[baseK] = 1
			}
		}
	}
	for len(wb.freshHops) > 0 {
		wb.nextHops = wb.nextHops[:0]
		for _, hk := range wb.freshHops {
			h := hk / stride
			if h >= maxHops {
				continue
			}
			baseK := hk - h*stride
			u := baseK / nodes
			mid := baseK % nodes
			nh := h + 1
			nhOff := nh * stride
			uOff := u * nodes
			for _, to := range wb.adj[mid] {
				nb := uOff + to
				nhk := nhOff + nb
				if wb.hopSeen[nhk] == 0 {
					wb.hopSeen[nhk] = 1
					wb.nextHops = append(wb.nextHops, nhk)
					if wb.minHops[nb] == 0 || uint8(nh) < wb.minHops[nb] {
						wb.minHops[nb] = uint8(nh)
					}
				}
			}
		}
		wb.freshHops, wb.nextHops = wb.nextHops, wb.freshHops
	}

	hopPairs := 0
	minHopSum := 0
	for k := 0; k < stride; k++ {
		if wb.minHops[k] > 0 {
			hopPairs++
			minHopSum += int(wb.minHops[k])
		}
	}

	return perturbSummary{
		p:          p,
		edgeCount:  len(wb.edges),
		reachCount: reachCount,
		cycleNodes: cycleNodes,
		hopPairs:   hopPairs,
		minHopSum:  minHopSum,
		weightSum:  weightSum,
	}
}

func validateSummary(s perturbSummary) (int, int) {
	errs := 0
	if !(s.edgeCount >= 180) {
		errs++
	}
	if !(s.reachCount >= s.edgeCount) {
		errs++
	}
	if !(s.cycleNodes >= 12) {
		errs++
	}
	if !(s.hopPairs > 0 && s.minHopSum >= s.hopPairs) {
		errs++
	}
	if errs > 0 {
		return 0, errs
	}
	return s.edgeCount + s.reachCount + s.cycleNodes + s.minHopSum, 0
}

type svcEdge struct {
	u    int
	v    int
	tier string
	cost int
}

var svcEdges = [...]svcEdge{
	{0, 4, "core", 3}, {0, 5, "edge", 5}, {1, 4, "core", 4}, {1, 6, "edge", 2},
	{2, 5, "core", 6}, {2, 7, "data", 3}, {3, 6, "data", 4}, {3, 7, "edge", 5},
	{4, 8, "core", 2}, {4, 9, "data", 6}, {5, 9, "edge", 3}, {5, 10, "core", 4},
	{6, 10, "edge", 5}, {6, 11, "data", 2}, {7, 11, "data", 3}, {7, 8, "edge", 4},
	{8, 12, "core", 3}, {8, 13, "data", 4}, {9, 13, "edge", 2}, {9, 14, "core", 3},
	{10, 14, "core", 5}, {10, 15, "edge", 3}, {11, 15, "data", 4}, {11, 12, "core", 2},
}

func runLogicQuery(q int) (int, int) {
	startNode := q % 4
	maxLeg1 := 3 + (q % 4)
	maxLeg2 := 3 + ((q / 4) % 4)
	maxLeg3 := 3 + ((q / 8) % 3)
	var wantTier string
	switch q % 3 {
	case 0:
		wantTier = "core"
	case 1:
		wantTier = "edge"
	default:
		wantTier = "data"
	}

	count := 0
	digest := 0
	// Branch 1: twoHop routes
	for _, e1 := range svcEdges {
		if e1.u != startNode || e1.cost > maxLeg1 {
			continue
		}
		for _, e2 := range svcEdges {
			if e2.u != e1.v || e2.cost > maxLeg2 {
				continue
			}
			if startNode != e2.v && e1.v != e2.v {
				d := startNode*3 + e1.v*7 + e2.v*13 + e2.cost*19 + len(e2.tier)
				if e1.tier == wantTier && count < 40 {
					count++
					digest += d
				}
				if e2.tier == wantTier && count < 40 {
					count++
					digest += d
				}
			}
		}
	}
	// Branch 2: threeHop routes
	for _, e1 := range svcEdges {
		if e1.u != startNode || e1.cost > maxLeg1 {
			continue
		}
		for _, e2 := range svcEdges {
			if e2.u != e1.v || e2.cost > maxLeg2 {
				continue
			}
			for _, e3 := range svcEdges {
				if e3.u != e2.v || e3.cost > maxLeg3 {
					continue
				}
				if startNode != e3.v && e1.v != e2.v {
					d := startNode*5 + e1.v*11 + e2.v*17 + e3.v*23 + e3.cost*29 + len(e3.tier)
					if e1.tier == wantTier && count < 40 {
						count++
						digest += d
					}
					if e3.tier == wantTier && count < 40 {
						count++
						digest += d
					}
				}
			}
		}
	}
	return count, digest
}

func showSummary(s perturbSummary) string {
	return fmt.Sprintf("{ p: %d, edgeCount: %d, reachCount: %d, cycleNodes: %d, hopPairs: %d, minHopSum: %d, weightSum: %d }",
		s.p, s.edgeCount, s.reachCount, s.cycleNodes, s.hopPairs, s.minHopSum, s.weightSum)
}

func main() {
	base := buildBaseEdges()
	wb := &workBufs{
		edges:     make([]edge, 0, len(base)+6),
		fresh:     make([]int, 0, 4096),
		nextFresh: make([]int, 0, 4096),
		freshHops: make([]int, 0, 8192),
		nextHops:  make([]int, 0, 8192),
	}

	summaries := make([]perturbSummary, 10)
	for p := 0; p < 10; p++ {
		summaries[p] = analyzePerturbation(wb, base, p)
	}
	sorted := make([]perturbSummary, len(summaries))
	copy(sorted, summaries)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].p < sorted[j].p })

	validCount := 0
	validCheckSum := 0
	for _, s := range sorted {
		v, errs := validateSummary(s)
		if errs == 0 {
			validCount++
			validCheckSum += v
		} else {
			validCheckSum += errs
		}
	}
	_, badErrCount := validateSummary(perturbSummary{p: 99, edgeCount: 10, reachCount: 5})

	totalSolutions := 0
	totalQueryDigest := 0
	for q := 0; q < 40; q++ {
		c, d := runLogicQuery(q)
		totalSolutions += c
		totalQueryDigest += d
	}

	totalReach := 0
	totalCycles := 0
	totalHopPairs := 0
	totalMinHops := 0
	for _, s := range summaries {
		totalReach += s.reachCount
		totalCycles += s.cycleNodes
		totalHopPairs += s.hopPairs
		totalMinHops += s.minHopSum
	}

	fmt.Printf("datalog perturbations=10 reach=%d cycles=%d hopPairs=%d minHopSum=%d\n",
		totalReach, totalCycles, totalHopPairs, totalMinHops)
	fmt.Printf("logic queries=40 solutions=%d digest=%d\n", totalSolutions, totalQueryDigest)
	fmt.Printf("validate ok=%d/10 sum=%d badErrs=%d\n", validCount, validCheckSum, badErrCount)
	fmt.Printf("first=%s\n", showSummary(sorted[0]))
	fmt.Printf("last=%s\n", showSummary(sorted[len(sorted)-1]))
}
