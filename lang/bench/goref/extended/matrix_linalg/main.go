package main

import (
	"fmt"
	"math"
)

const (
	luSize   = 96
	gridSize = 128
)

func buildLuMatrix(dst []float64, round int) {
	rf := float64(round)
	for i := 0; i < luSize; i++ {
		shiftCol := (i + 7) % luSize
		rowOff := i * luSize
		fi1 := float64(i + 1)
		for j := 0; j < luSize; j++ {
			d := i - j
			if d < 0 {
				d = -d
			}
			base := 0.35 * math.Sin(0.23*fi1-0.17*float64(j+1)+0.11*rf) / (1.0 + 0.25*float64(d))
			if j == shiftCol {
				dst[rowOff+j] = base + 8.0 + 0.25*math.Cos(0.19*float64(i)+0.31*rf)
			} else {
				dst[rowOff+j] = base
			}
		}
	}
}

func buildLuRhs(dst []float64, round int) {
	rf := float64(round)
	for i := 0; i < luSize; i++ {
		fi1 := float64(i + 1)
		dst[i] = math.Sin(0.37*fi1+0.19*rf) + 0.5*math.Cos(0.13*fi1)
	}
}

func luSolve(lu, aOrig, b, y, x []float64, piv []int) {
	copy(lu, aOrig)
	for i := 0; i < luSize; i++ {
		piv[i] = i
	}
	for k := 0; k < luSize; k++ {
		p := k
		best := math.Abs(lu[k*luSize+k])
		for r := k + 1; r < luSize; r++ {
			if v := math.Abs(lu[r*luSize+k]); v > best {
				best = v
				p = r
			}
		}
		if p != k {
			kOff := k * luSize
			pOff := p * luSize
			for j := 0; j < luSize; j++ {
				lu[kOff+j], lu[pOff+j] = lu[pOff+j], lu[kOff+j]
			}
			piv[k], piv[p] = piv[p], piv[k]
		}
		pivOff := k * luSize
		diag := lu[pivOff+k]
		for i := k + 1; i < luSize; i++ {
			rowOff := i * luSize
			factor := lu[rowOff+k] / diag
			lu[rowOff+k] = factor
			for j := k + 1; j < luSize; j++ {
				lu[rowOff+j] -= factor * lu[pivOff+j]
			}
		}
	}
	for i := 0; i < luSize; i++ {
		s := b[piv[i]]
		rowOff := i * luSize
		for j := 0; j < i; j++ {
			s -= lu[rowOff+j] * y[j]
		}
		y[i] = s
	}
	for i := luSize - 1; i >= 0; i-- {
		s := y[i]
		rowOff := i * luSize
		for j := i + 1; j < luSize; j++ {
			s -= lu[rowOff+j] * x[j]
		}
		x[i] = s / lu[rowOff+i]
	}
}

func matVec(dst, a, x []float64, n int) {
	for i := 0; i < n; i++ {
		var acc float64
		rowOff := i * n
		for j := 0; j < n; j++ {
			acc += a[rowOff+j] * x[j]
		}
		dst[i] = acc
	}
}

func powerIter(cells, v, cv []float64, iters int) float64 {
	var rq float64
	for it := iters; it >= 1; it-- {
		matVec(cv, cells, v, gridSize)
		var num, den, cnorm2 float64
		for i := 0; i < gridSize; i++ {
			num += v[i] * cv[i]
			den += v[i] * v[i]
			cnorm2 += cv[i] * cv[i]
		}
		rq = num / den
		if it <= 1 {
			return rq
		}
		invNorm := 1.0 / math.Sqrt(cnorm2)
		for i := 0; i < gridSize; i++ {
			v[i] = cv[i] * invNorm
		}
	}
	return rq
}

func main() {
	aOrig := make([]float64, luSize*luSize)
	lu := make([]float64, luSize*luSize)
	b := make([]float64, luSize)
	y := make([]float64, luSize)
	x := make([]float64, luSize)
	ax := make([]float64, luSize)
	piv := make([]int, luSize)

	var xSum, xMean, xMin, xMax, maxRes float64
	for round := 0; round < 48; round++ {
		buildLuMatrix(aOrig, round)
		buildLuRhs(b, round)
		luSolve(lu, aOrig, b, y, x, piv)
		matVec(ax, aOrig, x, luSize)
		var res2, sx float64
		mn, mx := x[0], x[0]
		for i := 0; i < luSize; i++ {
			d := ax[i] - b[i]
			res2 += d * d
			sx += x[i]
			if x[i] < mn {
				mn = x[i]
			}
			if x[i] > mx {
				mx = x[i]
			}
		}
		res := math.Sqrt(res2)
		xSum += sx
		xMean += sx / float64(luSize)
		if round == 0 {
			xMin, xMax = mn, mx
		} else {
			if mn < xMin {
				xMin = mn
			}
			if mx > xMax {
				xMax = mx
			}
		}
		if res > maxRes {
			maxRes = res
		}
	}

	aMat := make([]float64, gridSize*gridSize)
	bMat := make([]float64, gridSize*gridSize)
	cMat := make([]float64, gridSize*gridSize)
	v := make([]float64, gridSize)
	cv := make([]float64, gridSize)
	invSqrtN := 1.0 / math.Sqrt(float64(gridSize))

	var traceSum, eigSum, checkSum, cellMean, cellMin, cellMax float64
	for round := 0; round < 36; round++ {
		rf := float64(round)
		for i := 0; i < gridSize; i++ {
			rowOff := i * gridSize
			fi1 := float64(i + 1)
			for j := 0; j < gridSize; j++ {
				fj1 := float64(j + 1)
				diagA, diagB := 0.0, 0.0
				if i == j {
					diagA, diagB = 0.8, 0.6
				}
				aMat[rowOff+j] = 0.015 * (1.0 + 0.5*math.Sin(0.11*fi1+0.07*fj1+0.13*rf) + diagA)
				bMat[rowOff+j] = 0.015 * (1.0 + 0.5*math.Cos(0.09*fi1-0.13*fj1+0.17*rf) + diagB)
			}
		}
		clear(cMat)
		for i := 0; i < gridSize; i++ {
			iOff := i * gridSize
			cRow := cMat[iOff : iOff+gridSize]
			for k := 0; k < gridSize; k++ {
				aik := aMat[iOff+k]
				bRow := bMat[k*gridSize : k*gridSize+gridSize]
				for j := 0; j < gridSize; j++ {
					cRow[j] += aik * bRow[j]
				}
			}
		}
		for i := 0; i < gridSize; i++ {
			iOff := i * gridSize
			for j := 0; j < gridSize; j++ {
				cMat[iOff+j] += aMat[j*gridSize+i]
			}
		}
		var trace, gSum float64
		for i := 0; i < gridSize; i++ {
			trace += cMat[i*gridSize+i]
		}
		cMin, cMax := cMat[0], cMat[0]
		for _, val := range cMat {
			gSum += val
			if val < cMin {
				cMin = val
			}
			if val > cMax {
				cMax = val
			}
		}
		for i := 0; i < gridSize; i++ {
			v[i] = invSqrtN + 0.001*float64(i%7)
		}
		eig := powerIter(cMat, v, cv, 20)
		traceSum += trace
		eigSum += eig
		checkSum += gSum
		cellMean += gSum / float64(gridSize*gridSize)
		if round == 0 {
			cellMin, cellMax = cMin, cMax
		} else {
			if cMin < cellMin {
				cellMin = cMin
			}
			if cMax > cellMax {
				cellMax = cMax
			}
		}
	}

	fmt.Printf("lu_res=%.6f lu_xsum=%.6f lu_xmean=%.6f lu_xmin=%.6f lu_xmax=%.6f grid_trace=%.6f grid_eig=%.6f grid_sum=%.6f grid_mean=%.6f grid_min=%.6f grid_max=%.6f\n",
		maxRes, xSum, xMean, xMin, xMax, traceSum, eigSum, checkSum, cellMean, cellMin, cellMax)
}
