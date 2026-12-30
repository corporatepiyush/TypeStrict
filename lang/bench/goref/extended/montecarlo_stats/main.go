package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	sampleCount = 250000
	twoPi       = 6.283185307179586
	inv2p32     = 1.0 / 4294967296.0
)

func fillUniforms(buf []float64, state uint32) uint32 {
	s := state
	for i := range buf {
		s = s*1664525 + 1013904223
		buf[i] = (float64(s) + 0.5) * inv2p32
	}
	return s
}

func normCdf(x float64) float64 {
	ax := math.Abs(x) / 1.4142135623730951
	t := 1.0 / (1.0 + 0.3275911*ax)
	poly := t * (0.254829592 +
		t*(-0.284496736+
			t*(1.421413741+
				t*(-1.453152027+t*1.061405429))))
	erfcApprox := poly * math.Exp(-ax*ax)
	if x >= 0.0 {
		return 1.0 - 0.5*erfcApprox
	}
	return 0.5 * erfcApprox
}

func main() {
	u1 := make([]float64, sampleCount)
	u2 := make([]float64, sampleCount)
	u3 := make([]float64, sampleCount)
	zCos := make([]float64, sampleCount)
	ord := make([]float64, sampleCount)
	weights := make([]float64, sampleCount)
	var wSum float64
	for i := 0; i < sampleCount; i++ {
		w := 1.0 / (1.0 + float64(i%16))
		weights[i] = w
		wSum += w
	}

	var state uint32 = 123456789
	const batches = 3
	const nf = float64(sampleCount)

	var mcCallSum, bsCallSum, mcPutSum, bsPutSum float64
	var int3dSum, meanSum, varSum, skewSum, kurtSum float64
	var minVal, maxVal, wMeanSum, cumMidSum, cumEndSum float64
	var medianSum, q95Sum float64
	var histCounts [16]int64

	for batch := 0; batch < batches; batch++ {
		bf := float64(batch)
		state = fillUniforms(u1, state)
		state = fillUniforms(u2, state)
		state = fillUniforms(u3, state)

		const s0 = 100.0
		strike := 100.0 + 5.0*bf
		const rate = 0.05
		sigma := 0.18 + 0.03*bf
		const maturity = 1.0
		drift := (rate - 0.5*sigma*sigma) * maturity
		volT := sigma * math.Sqrt(maturity)
		disc := math.Exp(-rate * maturity)

		var callSum1, callSum2, putSum1, putSum2 float64
		var int3d, zSum, wzSum, cumMid float64
		zMin := math.Inf(1)
		zMax := math.Inf(-1)

		for i := 0; i < sampleCount; i++ {
			a, b, c := u1[i], u2[i], u3[i]
			r := math.Sqrt(-2.0 * math.Log(a))
			theta := twoPi * b
			zc := r * math.Cos(theta)
			zs := r * math.Sin(theta)
			zCos[i] = zc

			st1 := s0 * math.Exp(drift+volT*zc)
			st2 := s0 * math.Exp(drift+volT*zs)
			if st1 > strike {
				callSum1 += st1 - strike
			} else {
				putSum1 += strike - st1
			}
			if st2 > strike {
				callSum2 += st2 - strike
			} else {
				putSum2 += strike - st2
			}

			int3d += math.Sin(a) * math.Exp(-b*b) * math.Cos(c)

			zSum += zc
			if i == 125000 {
				cumMid = zSum
			}
			if zc < zMin {
				zMin = zc
			}
			if zc > zMax {
				zMax = zc
			}
			wzSum += zc * weights[i]

			if zc >= -4.0 && zc < 4.0 {
				bin := int((zc - (-4.0)) / 0.5)
				if bin >= 16 {
					bin = 15
				}
				histCounts[bin]++
			}
		}

		mcCall := 0.5 * (callSum1/nf + callSum2/nf) * disc
		mcPut := 0.5 * (putSum1/nf + putSum2/nf) * disc
		d1 := (math.Log(s0/strike) + (rate+0.5*sigma*sigma)*maturity) / volT
		d2 := d1 - volT
		bsCall := s0*normCdf(d1) - strike*disc*normCdf(d2)
		bsPut := strike*disc*normCdf(-d2) - s0*normCdf(-d1)

		mu := zSum / nf
		var s2, s3, s4 float64
		for i := 0; i < sampleCount; i++ {
			d := zCos[i] - mu
			d2v := d * d
			s2 += d2v
			s3 += d2v * d
			s4 += d2v * d2v
		}
		variance := s2 / nf
		sd := math.Sqrt(variance)
		skewness := (s3 / nf) / (sd * sd * sd)
		kurtosis := (s4 / nf) / (variance * variance)

		copy(ord, zCos)
		slices.Sort(ord)
		median := 0.5 * (ord[124999] + ord[125000])
		q95 := ord[237500]

		mcCallSum += mcCall
		bsCallSum += bsCall
		mcPutSum += mcPut
		bsPutSum += bsPut
		int3dSum += int3d / nf
		meanSum += mu
		varSum += variance
		skewSum += skewness
		kurtSum += kurtosis
		if batch == 0 {
			minVal, maxVal = zMin, zMax
		} else {
			if zMin < minVal {
				minVal = zMin
			}
			if zMax > maxVal {
				maxVal = zMax
			}
		}
		wMeanSum += wzSum / wSum
		cumMidSum += cumMid
		cumEndSum += zSum
		medianSum += median
		q95Sum += q95
	}

	var histSum int64
	var sb strings.Builder
	for i, c := range histCounts {
		histSum += c
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatInt(c, 10))
	}

	const bf = float64(batches)
	fmt.Printf("mc_call=%.6f bs_call=%.6f mc_put=%.6f bs_put=%.6f int3d=%.6f mean=%.6f var=%.6f skew=%.6f kurt=%.6f min=%.6f max=%.6f wmean=%.6f cum_mid=%.6f cum_end=%.6f median=%.6f q95=%.6f hsum=%d hist=%s\n",
		mcCallSum/bf, bsCallSum/bf, mcPutSum/bf, bsPutSum/bf, int3dSum/bf,
		meanSum/bf, varSum/bf, skewSum/bf, kurtSum/bf, minVal, maxVal,
		wMeanSum/bf, cumMidSum, cumEndSum, medianSum/bf, q95Sum/bf, histSum, sb.String())
}
