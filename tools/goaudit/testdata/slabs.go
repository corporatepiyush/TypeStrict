package main

type pair struct{ a, b int }

var kept []*pair

var keep *pair

// slab: loop
func eachItsOwn(in []int) {
	for _, x := range in {
		kept = append(kept, &pair{a: x}) // one for every item
	}
}

// slab: together
func twoAtOnce() {
	first := &pair{a: 1}
	second := &pair{a: 2}
	kept = append(kept, first, second)
}

// slab: none
func oneAlone() {
	keep = &pair{}
}

// slab: none
func sizedAtRunTime(n int) (out [][]int) {
	for i := range n {
		out = append(out, make([]int, i))
	}
	return out
}

// slab: none
func onTheStack(in []int) (total int) {
	for _, x := range in {
		p := &pair{a: x}
		total += p.a
	}
	return total
}

func one(x int) *pair { return &pair{a: x} }

func some(x int) {
	if x > 0 {
		kept = append(kept, one(x), one(x+1), one(x+2))
		return
	}
	keep = one(x)
}

// slab: calls
func throughOthers(in []int) {
	for _, x := range in {
		some(x)
	}
}

func oneOfTwo(x int) {
	switch {
	case x > 0:
		keep = &pair{a: 1}
	default:
		keep = &pair{a: 2}
	}
}

// slab: none
func oneWayOnly(in []int) {
	for _, x := range in {
		oneOfTwo(x)
	}
}

func deep(n int) {
	if n > 0 {
		kept = append(kept, &pair{a: n})
		deep(n - 1)
		deep(n - 2)
	}
}

func fail(x int) { kept = append(kept, one(x), one(x)) }

// slab: none
func throughRecursionOrFailure(in []int) {
	for _, x := range in {
		deep(x)
		fail(x)
	}
}

// slab: loop
func moved(in []int) {
	for _, x := range in {
//line elsewhere.txt:7
		kept = append(kept, &pair{a: x}) // the line directive says it is somewhere else
	}
}

func main() {}
