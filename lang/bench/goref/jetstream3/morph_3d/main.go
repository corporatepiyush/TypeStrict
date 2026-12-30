package main

import (
	"fmt"
	"math"
)

const (
	loops    = 15
	nx       = 120
	nz       = 120
	meshSize = nx * nz * 3
	pi       = 3.141592653589793
	pi2nx    = pi * 8.0 / 120.0
)

func morph(a []float64, f float64) {
	_ = a[meshSize-1]
	f30 := -(50.0 * math.Sin(f*pi*2.0))
	negF30 := -f30
	for i := 0; i < nz; i++ {
		rowBase := 3*i*nx + 1
		for j := 0; j < nx; j++ {
			a[rowBase+3*j] = math.Sin(float64(j-1)*pi2nx) * negF30
		}
	}
}

func main() {
	a := make([]float64, meshSize)
	passed := 0
	absTotal := 0.0
	sample := 0.0

	for r := 0; r < 40; r++ {
		clear(a)
		for step := 0; step < loops; step++ {
			morph(a, float64(step)/float64(loops))
		}
		diagSum := 0.0
		absSum := 0.0
		for i := 0; i < nx; i++ {
			v := a[3*(i*nx+i)+1]
			diagSum += v
			absSum += math.Abs(v)
		}
		if math.Abs(diagSum) < 1e-13 {
			passed++
		}
		absTotal += absSum
		sample = a[3*(5*nx+7)+1]
	}

	fmt.Printf("%d %.6f %.6f\n", passed, absTotal, sample)
}
