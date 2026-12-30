package main

import (
	"fmt"
	"math"
)

const size = 400

func times(dst, src *[size]float64) {
	for i := 0; i < size; i++ {
		var sum float64
		for j := 0; j < size; j++ {
			ij := i + j
			sum += (1.0 / float64(ij*(ij+1)/2+i+1)) * src[j]
		}
		dst[i] = sum
	}
}

func transposed(dst, src *[size]float64) {
	for i := 0; i < size; i++ {
		var sum float64
		for j := 0; j < size; j++ {
			ij := i + j
			sum += (1.0 / float64(ij*(ij+1)/2+j+1)) * src[j]
		}
		dst[i] = sum
	}
}

func twice(dst, tmp, src *[size]float64) {
	times(tmp, src)
	transposed(dst, tmp)
}

func dot(a, b *[size]float64) float64 {
	var s float64
	for i := 0; i < size; i++ {
		s += a[i] * b[i]
	}
	return s
}

func main() {
	var u, v, tmp [size]float64
	for i := 0; i < size; i++ {
		u[i] = 1.0
	}
	for k := 10; ; k-- {
		twice(&v, &tmp, &u)
		if k <= 1 {
			break
		}
		twice(&u, &tmp, &v)
	}
	fmt.Printf("%.9f\n", math.Sqrt(dot(&u, &v)/dot(&v, &v)))
}
