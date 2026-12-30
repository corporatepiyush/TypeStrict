// fmt.Println on the same float64 values: Go formats them differently.
package main

import (
	"fmt"
	"math"
)

func main() {
	a, b, z := 0.1, 0.2, 0.0
	fmt.Println(math.Pow(2, 70), 1/z, 1e21, a+b, 100.0/3, math.Copysign(0, -1))
}
