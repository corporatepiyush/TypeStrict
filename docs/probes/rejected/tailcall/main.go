//go:build ignore

// A call in tail position still grows the stack: Go does not eliminate it.
// Expected to crash; checked by ../check.sh.
package main

func loop(n, acc int) int {
	if n == 0 {
		return acc
	}
	return loop(n-1, acc+1)
}

func main() { println(loop(100_000_000, 0)) }
