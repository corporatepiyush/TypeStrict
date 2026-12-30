package main

import (
	"fmt"
	"math"
)

const twoThirds = 2.0 / 3.0

type sums struct {
	a1, a2, a3, a4, a5, a6, a7, a8, a9 float64
}

func partial(n int) sums {
	var a1, a2, a3, a4, a5, a6, a7, a8, a9 float64
	alt := -1.0
	for k := 1; k <= n; k++ {
		kf := float64(k)
		k2 := kf * kf
		k3 := k2 * kf
		sk, ck := math.Sincos(kf)
		alt = -alt

		a1 += math.Pow(twoThirds, kf-1.0)
		a2 += math.Pow(kf, -0.5)
		a3 += 1.0 / (kf * (kf + 1.0))
		a4 += 1.0 / (k3 * sk * sk)
		a5 += 1.0 / (k3 * ck * ck)
		a6 += 1.0 / kf
		a7 += 1.0 / k2
		a8 += alt / kf
		a9 += alt / (2.0*kf - 1.0)
	}
	return sums{a1, a2, a3, a4, a5, a6, a7, a8, a9}
}

func main() {
	var s sums
	for r := 0; r < 30; r++ {
		for i := 1024; i <= 16384; i *= 2 {
			p := partial(i)
			s.a1 += p.a1
			s.a2 += p.a2
			s.a3 += p.a3
			s.a4 += p.a4
			s.a5 += p.a5
			s.a6 += p.a6
			s.a7 += p.a7
			s.a8 += p.a8
			s.a9 += p.a9
		}
	}
	classic := s.a6 + s.a7 + s.a8 + s.a9
	trig := s.a1 + s.a2 + s.a3 + s.a4 + s.a5
	fmt.Printf("%.6f %.6f %.6f %.6f %.6f %.6f %.6f %.6f %.6f %.6f %.6f\n",
		classic, trig, s.a1, s.a2, s.a3, s.a4, s.a5, s.a6, s.a7, s.a8, s.a9)
}
