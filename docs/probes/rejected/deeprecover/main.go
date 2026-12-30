//go:build ignore

// Expected to crash: recover cannot catch Go's stack overflow.
package main

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

func main() {
	defer func() { println("recovered", recover() != nil) }()
	println(depth(100_000_000))
}
