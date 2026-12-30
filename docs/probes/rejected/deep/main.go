//go:build ignore

package main

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

func main() { println(depth(100_000_000)) }
