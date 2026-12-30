package main

import "fmt"

func ack(m, n int) int {
	if m == 0 {
		return n + 1
	}
	if n == 0 {
		return ack(m-1, 1)
	}
	return ack(m-1, ack(m, n-1))
}

func fib(n int) int {
	if n < 2 {
		return 1
	}
	return fib(n-2) + fib(n-1)
}

func tak(x, y, z int) int {
	if y >= x {
		return z
	}
	return tak(tak(x-1, y, z), tak(y-1, z, x), tak(z-1, x, y))
}

func oneRound() int {
	result := 0
	for i := 3; i <= 5; i++ {
		result += ack(3, i)
		result += fib(17 + i)
		result += tak(3*i+3, 2*i+2, i+1)
	}
	return result
}

func main() {
	single := oneRound()
	total := 0
	for r := 0; r < 200; r++ {
		total += oneRound()
	}
	fmt.Printf("%d %d\n", single, total)
}
