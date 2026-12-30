package main

import (
	"fmt"
	"strings"
)

type node struct {
	left  *node
	right *node
}

func makeTree(depth int) *node {
	if depth <= 0 {
		return nil
	}
	return &node{
		left:  makeTree(depth - 1),
		right: makeTree(depth - 1),
	}
}

func count(t *node) int {
	if t == nil {
		return 1
	}
	return 1 + count(t.left) + count(t.right)
}

func main() {
	const deepest = 18
	kept := makeTree(deepest)

	var out strings.Builder
	for depth := 4; depth <= deepest; depth += 2 {
		trees := 1 << (deepest - depth + 4)
		total := 0
		for i := 0; i < trees; i++ {
			total += count(makeTree(depth))
		}
		if out.Len() > 0 {
			out.WriteByte(' ')
		}
		fmt.Fprintf(&out, "%d@%d:%d", trees, depth, total)
	}
	fmt.Printf("%s kept %d\n", out.String(), count(kept))
}
