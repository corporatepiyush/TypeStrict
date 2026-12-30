package main

import (
	"fmt"
	"math"
)

const (
	fftN    = 8192
	logN    = 13
	twoPi   = 6.283185307179586
	firTaps = 32
)

var bitRev [fftN]int

func init() {
	for i := 0; i < fftN; i++ {
		x := i
		acc := 0
		for b := 0; b < logN; b++ {
			acc = (acc << 1) | (x & 1)
			x >>= 1
		}
		bitRev[i] = acc
	}
}

func fftInPlace(re, im []float64, invert bool) {
	for i := 0; i < fftN; i++ {
		j := bitRev[i]
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	sign := -1.0
	if invert {
		sign = 1.0
	}
	for half := 1; half < fftN; half <<= 1 {
		step := half << 1
		ang := sign * twoPi / float64(step)
		for j := 0; j < half; j++ {
			theta := ang * float64(j)
			wRe := math.Cos(theta)
			wIm := math.Sin(theta)
			for base := 0; base < fftN; base += step {
				uIdx := base + j
				vIdx := uIdx + half
				uRe, uIm := re[uIdx], im[uIdx]
				vRe, vIm := re[vIdx], im[vIdx]
				tRe := vRe*wRe - vIm*wIm
				tIm := vRe*wIm + vIm*wRe
				re[uIdx] = uRe + tRe
				im[uIdx] = uIm + tIm
				re[vIdx] = uRe - tRe
				im[vIdx] = uIm - tIm
			}
		}
	}
	if invert {
		invN := 1.0 / float64(fftN)
		for i := 0; i < fftN; i++ {
			re[i] *= invN
			im[i] *= invN
		}
	}
}

func main() {
	sig := make([]float64, fftN)
	ker := make([]float64, fftN)
	specRe := make([]float64, fftN)
	specIm := make([]float64, fftN)
	backRe := make([]float64, fftN)
	backIm := make([]float64, fftN)
	powerSpec := make([]float64, fftN)
	acRe := make([]float64, fftN)
	acIm := make([]float64, fftN)
	kerRe := make([]float64, fftN)
	kerIm := make([]float64, fftN)
	prodRe := make([]float64, fftN)
	prodIm := make([]float64, fftN)
	invN := 1.0 / float64(fftN)

	var peakSum, timeEnergySum, freqEnergySum float64
	var parsevalMaxErr, roundtripMaxErr, convMaxErr float64
	var convEnergySum, autoCorrLag0Sum float64

	for round := 0; round < 8; round++ {
		rf := float64(round)
		f1 := float64(5 + round*7)
		f2 := float64(31 + round*11)
		f3 := float64(127 + round*19)
		f4 := float64(509 + round*23)
		for k := 0; k < fftN; k++ {
			t := twoPi * float64(k) * invN
			sig[k] = math.Sin(f1*t) +
				0.6*math.Cos(f2*t+0.3*rf) +
				0.35*math.Sin(f3*t-0.2*rf) +
				0.15*math.Cos(f4*t+0.1*rf)
		}

		copy(specRe, sig)
		clear(specIm)
		fftInPlace(specRe, specIm, false)

		var peak, timeEnergy, powerSum float64
		for k := 0; k < fftN; k++ {
			p := specRe[k]*specRe[k] + specIm[k]*specIm[k]
			powerSpec[k] = p
			powerSum += p
			if mag := math.Sqrt(p); mag > peak {
				peak = mag
			}
			timeEnergy += sig[k] * sig[k]
		}
		freqEnergy := powerSum * invN
		if err := math.Abs(timeEnergy - freqEnergy); err > parsevalMaxErr {
			parsevalMaxErr = err
		}

		copy(backRe, specRe)
		copy(backIm, specIm)
		fftInPlace(backRe, backIm, true)
		var rtErr float64
		for k := 0; k < fftN; k++ {
			if d := math.Abs(sig[k] - backRe[k]); d > rtErr {
				rtErr = d
			}
		}
		if rtErr > roundtripMaxErr {
			roundtripMaxErr = rtErr
		}

		copy(acRe, powerSpec)
		clear(acIm)
		fftInPlace(acRe, acIm, true)
		autoCorrLag0Sum += acRe[0]

		for ch := 0; ch < 7; ch++ {
			clear(ker)
			cf := float64(ch)
			for k := 0; k < firTaps; k++ {
				ker[k] = (1.0 / float64(k+1)) * math.Cos((0.2+0.07*cf)*float64(k)+0.1*rf)
			}
			copy(kerRe, ker)
			clear(kerIm)
			fftInPlace(kerRe, kerIm, false)
			for k := 0; k < fftN; k++ {
				prodRe[k] = specRe[k]*kerRe[k] - specIm[k]*kerIm[k]
				prodIm[k] = specRe[k]*kerIm[k] + specIm[k]*kerRe[k]
			}
			fftInPlace(prodRe, prodIm, true)

			var cErr, cEnergy float64
			for idx := 0; idx < fftN; idx++ {
				var acc float64
				for m := 0; m < firTaps; m++ {
					sIdx := idx - m
					if sIdx < 0 {
						sIdx += fftN
					}
					acc += ker[m] * sig[sIdx]
				}
				if d := math.Abs(prodRe[idx] - acc); d > cErr {
					cErr = d
				}
				cEnergy += prodRe[idx] * prodRe[idx]
			}
			if cErr > convMaxErr {
				convMaxErr = cErr
			}
			convEnergySum += cEnergy
		}

		peakSum += peak
		timeEnergySum += timeEnergy
		freqEnergySum += freqEnergy
	}

	fmt.Printf("peak=%.6f timeE=%.6f freqE=%.6f parsevalErr=%.6f rtErr=%.6f convErr=%.6f convE=%.6f ac0=%.6f\n",
		peakSum, timeEnergySum, freqEnergySum, parsevalMaxErr, roundtripMaxErr, convMaxErr, convEnergySum, autoCorrLag0Sum)
}
