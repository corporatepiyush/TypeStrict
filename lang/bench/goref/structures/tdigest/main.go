package main

import (
	"fmt"
	"math"
	"os"
)

const (
	compression  = 200.0
	scaleFactor  = compression / (2.0 * math.Pi)
	invScaleMul  = (2.0 * math.Pi) / compression
	maxScaleVal  = compression * 0.25
	bufferLimit  = 500
	streamLength = 200000
)

type centre struct {
	mean   float64
	weight float64
}

type tdigest struct {
	centres []centre
	buffer  []float64
	count   float64
}

func scale(q float64) float64 {
	return scaleFactor * math.Asin(2.0*q-1.0)
}

func maxCumWeight(before, total, invTotal float64) float64 {
	kLimit := scale(before*invTotal) + 1.0
	if kLimit >= maxScaleVal {
		return total + 1.0
	}
	return 0.5 * (math.Sin(kLimit*invScaleMul) + 1.0) * total
}

func sortCentres(a []centre) {
	if len(a) <= 1 {
		return
	}
	quickSortCentres(a, 0, len(a)-1)
}

func quickSortCentres(a []centre, lo, hi int) {
	for hi-lo > 16 {
		mid := lo + (hi-lo)>>1
		if a[mid].mean < a[lo].mean {
			a[lo], a[mid] = a[mid], a[lo]
		}
		if a[hi].mean < a[lo].mean {
			a[lo], a[hi] = a[hi], a[lo]
		}
		if a[hi].mean < a[mid].mean {
			a[mid], a[hi] = a[hi], a[mid]
		}
		pivot := a[mid].mean
		i, j := lo, hi
		for {
			for a[i].mean < pivot {
				i++
			}
			for a[j].mean > pivot {
				j--
			}
			if i >= j {
				break
			}
			a[i], a[j] = a[j], a[i]
			i++
			j--
		}
		if j-lo < hi-j {
			quickSortCentres(a, lo, j)
			lo = j + 1
		} else {
			quickSortCentres(a, j+1, hi)
			hi = j
		}
	}
	for i := lo + 1; i <= hi; i++ {
		v := a[i]
		j := i - 1
		for j >= lo && a[j].mean > v.mean {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = v
	}
}

func (t *tdigest) compress() {
	for _, x := range t.buffer {
		t.centres = append(t.centres, centre{mean: x, weight: 1.0})
	}
	t.buffer = t.buffer[:0]
	if len(t.centres) <= 1 {
		return
	}

	sortCentres(t.centres)

	total := t.count
	invTotal := 1.0 / total
	held := t.centres[0]
	before := 0.0
	limit := maxCumWeight(0.0, total, invTotal)
	write := 0

	for i := 1; i < len(t.centres); i++ {
		c := t.centres[i]
		if before+held.weight+c.weight <= limit {
			w := held.weight + c.weight
			held.mean += (c.mean - held.mean) * c.weight / w
			held.weight = w
		} else {
			t.centres[write] = held
			write++
			before += held.weight
			limit = maxCumWeight(before, total, invTotal)
			held = c
		}
	}
	t.centres[write] = held
	t.centres = t.centres[:write+1]
}

func (t *tdigest) add(x float64) {
	t.buffer = append(t.buffer, x)
	t.count++
	if len(t.buffer) >= bufferLimit {
		t.compress()
	}
}

func (t *tdigest) quantile(q float64) float64 {
	target := q * t.count
	before := 0.0
	val := 0.0
	for _, c := range t.centres {
		before += c.weight
		val = c.mean
		if target <= before {
			return val
		}
	}
	return val
}

func radixSort20(a []int32) {
	tmp := make([]int32, len(a))
	var cnt [1024]int
	for _, v := range a {
		cnt[v&0x3ff]++
	}
	sum := 0
	for i := range cnt {
		c := cnt[i]
		cnt[i] = sum
		sum += c
	}
	for _, v := range a {
		b := v & 0x3ff
		tmp[cnt[b]] = v
		cnt[b]++
	}
	clear(cnt[:])
	for _, v := range tmp {
		cnt[v>>10]++
	}
	sum = 0
	for i := range cnt {
		c := cnt[i]
		cnt[i] = sum
		sum += c
	}
	for _, v := range tmp {
		b := v >> 10
		a[cnt[b]] = v
		cnt[b]++
	}
}

func rankOk(sorted []int32, value, q float64) bool {
	n := float64(len(sorted))
	lowF := n * (q - 0.01)
	if lowF < 0 {
		lowF = 0
	}
	highF := n * (q + 0.01)
	if highF > n-1 {
		highF = n - 1
	}
	low := int(lowF)
	high := int(highF)
	return float64(sorted[low]) <= value && value <= float64(sorted[high])
}

func nextSeed(seed int64) int64 {
	return (seed*1103515245 + 12345) & 0x7fffffff
}

func main() {
	t := tdigest{
		centres: make([]centre, 0, 1024),
		buffer:  make([]float64, 0, bufferLimit),
	}
	exact := make([]int32, streamLength)

	seed := int64(53)
	for i := 0; i < streamLength; i++ {
		seed = nextSeed(seed)
		a := (seed >> 8) % 1000
		seed = nextSeed(seed)
		x := a*a + (seed>>8)%1000
		t.add(float64(x))
		exact[i] = int32(x)
	}
	t.compress()

	radixSort20(exact)

	qs := [...]float64{0.01, 0.1, 0.25, 0.5, 0.75, 0.9, 0.99}
	var good [len(qs)]byte
	for i, q := range qs {
		if rankOk(exact, t.quantile(q), q) {
			good[i] = 'y'
		} else {
			good[i] = 'n'
		}
	}

	out := fmt.Appendf(make([]byte, 0, 128), "n=%d centres_few=%t %s median=%d\n",
		len(exact), len(t.centres) < 500, string(good[:]), exact[100000])
	_, _ = os.Stdout.Write(out)
}
