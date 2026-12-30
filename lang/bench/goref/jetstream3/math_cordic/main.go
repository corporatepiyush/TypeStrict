package main

import "fmt"

const agConst = 0.6072529350

var angles = [12]float64{
	45.0 * 65536.0,
	26.565 * 65536.0,
	14.0362 * 65536.0,
	7.12502 * 65536.0,
	3.57633 * 65536.0,
	1.78991 * 65536.0,
	0.895174 * 65536.0,
	0.447614 * 65536.0,
	0.223811 * 65536.0,
	0.111906 * 65536.0,
	0.055953 * 65536.0,
	0.027977 * 65536.0,
}

func cordicsincos(target float64) float64 {
	x := agConst * 65536.0
	y := 0.0
	targetAngle := target * 65536.0
	currAngle := 0.0
	for step := uint(0); step < 12; step++ {
		dx := float64(int32(y) >> step)
		dy := float64(int32(x) >> step)
		if targetAngle > currAngle {
			x -= dx
			y += dy
			currAngle += angles[step]
		} else {
			x += dx
			y -= dy
			currAngle -= angles[step]
		}
	}
	return (x / 65536.0) * (y / 65536.0)
}

func runBatch(runs int, target float64) float64 {
	total := 0.0
	for i := 0; i < runs; i++ {
		total += cordicsincos(target)
	}
	return total
}

func main() {
	single := runBatch(25000, 28.027)
	total := 0.0
	for r := 0; r < 80; r++ {
		total += runBatch(25000, 28.027)
	}
	fmt.Printf("%.9f %.6f\n", single, total)
}
