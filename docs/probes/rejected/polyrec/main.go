//go:build ignore

package main

type P[A any] struct{ a, b A }

func f[A any](n int, x A) int {
	if n == 0 {
		return 0
	}
	return f(n-1, P[A]{x, x})
}

func main() { f(3, 1) }
