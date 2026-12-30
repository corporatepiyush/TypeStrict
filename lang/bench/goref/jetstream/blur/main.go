package main

import "fmt"

const (
	width       = 400
	height      = 300
	radius      = 6
	totalWeight = 49.0
)

type image [height][width]float64

var weights = [2*radius + 1]float64{1, 2, 3, 4, 5, 6, 7, 6, 5, 4, 3, 2, 1}

func clamp(n, limit int) int {
	if n < 0 {
		return 0
	}
	if n >= limit {
		return limit - 1
	}
	return n
}

func passAcross(dst, src *image) {
	for r := 0; r < height; r++ {
		sr := &src[r]
		dr := &dst[r]

		for c := 0; c < radius; c++ {
			sum := 0.0
			for k := 0; k < 2*radius+1; k++ {
				sum += weights[k] * sr[clamp(c+k-radius, width)]
			}
			dr[c] = sum / totalWeight
		}

		for c := radius; c < width-radius; c++ {
			sum := sr[c-6] + 2.0*sr[c-5] + 3.0*sr[c-4] + 4.0*sr[c-3] + 5.0*sr[c-2] + 6.0*sr[c-1] +
				7.0*sr[c] + 6.0*sr[c+1] + 5.0*sr[c+2] + 4.0*sr[c+3] + 3.0*sr[c+4] + 2.0*sr[c+5] + sr[c+6]
			dr[c] = sum / totalWeight
		}

		for c := width - radius; c < width; c++ {
			sum := 0.0
			for k := 0; k < 2*radius+1; k++ {
				sum += weights[k] * sr[clamp(c+k-radius, width)]
			}
			dr[c] = sum / totalWeight
		}
	}
}

func passDown(dst, src *image) {
	for r := 0; r < height; r++ {
		r0 := &src[clamp(r-6, height)]
		r1 := &src[clamp(r-5, height)]
		r2 := &src[clamp(r-4, height)]
		r3 := &src[clamp(r-3, height)]
		r4 := &src[clamp(r-2, height)]
		r5 := &src[clamp(r-1, height)]
		r6 := &src[r]
		r7 := &src[clamp(r+1, height)]
		r8 := &src[clamp(r+2, height)]
		r9 := &src[clamp(r+3, height)]
		r10 := &src[clamp(r+4, height)]
		r11 := &src[clamp(r+5, height)]
		r12 := &src[clamp(r+6, height)]
		dr := &dst[r]

		for c := 0; c < width; c++ {
			sum := r0[c] + 2.0*r1[c] + 3.0*r2[c] + 4.0*r3[c] + 5.0*r4[c] + 6.0*r5[c] +
				7.0*r6[c] + 6.0*r7[c] + 5.0*r8[c] + 4.0*r9[c] + 3.0*r10[c] + 2.0*r11[c] + r12[c]
			dr[c] = sum / totalWeight
		}
	}
}

func main() {
	var p, tmp image

	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			i := r*width + c
			p[r][c] = float64((i*7919 + r*31) % 256)
		}
	}

	for n := 0; n < 4; n++ {
		passAcross(&tmp, &p)
		passDown(&p, &tmp)
	}

	sum := 0.0
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			sum += p[r][c]
		}
	}
	fmt.Printf("%.3f %.6f\n", sum, p[12345/width][12345%width])
}
