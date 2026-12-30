package main

import "fmt"

const modVal int64 = 1000003

func isPrime(n int64) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	for d := int64(3); d*d <= n; d += 2 {
		if n%d == 0 {
			return false
		}
	}
	return true
}

func taylorExp(x float64, terms int) float64 {
	term := 1.0
	acc := 0.0
	for k := 0; k < terms; k++ {
		acc += term
		term = term * x / float64(k+1)
	}
	return acc
}

func taylorSin(x float64, terms int) float64 {
	negX2 := -x * x
	term := x
	acc := 0.0
	for k := 0; k < terms; k++ {
		acc += term
		term = term * negX2 / float64((2*k+2)*(2*k+3))
	}
	return acc
}

func main() {
	// A. Collatz stopping-time stream pipeline over 25,000 seeds.
	const collatzCap = 500
	var collatzTotalSteps int64
	var collatzMaxPeak int64
	for start := int64(2); start < 25002; start++ {
		n := start
		peak := start
		var steps int64
		for n > 1 && steps < collatzCap {
			if n > peak {
				peak = n
			}
			if n%2 == 0 {
				n /= 2
			} else {
				n = n*3 + 1
			}
			steps++
		}
		collatzTotalSteps += steps
		if peak > collatzMaxPeak {
			collatzMaxPeak = peak
		}
	}

	// B. Endless Fibonacci + Tribonacci streams: drop 12 / drop 7, zip, map, filter, scan, take(300000), fold.
	var fa, fb int64 = 0, 1
	for i := 0; i < 12; i++ {
		fa, fb = fb, (fa+fb)%modVal
	}
	var ta, tb, tc int64 = 0, 1, 1
	for i := 0; i < 7; i++ {
		ta, tb, tc = tb, tc, (ta+tb+tc)%modVal
	}
	var scanAcc, fibTribAcc int64
	for taken := 0; taken < 300000; {
		f := fa
		fa, fb = fb, (fa+fb)%modVal
		t := ta
		ta, tb, tc = tb, tc, (ta+tb+tc)%modVal
		v := (f*3 + t*5) % modVal
		if v%4 != 0 {
			scanAcc = (scanAcc + v) % modVal
			fibTribAcc = (fibTribAcc + scanAcc) % modVal
			taken++
		}
	}

	// C. Endless prime-candidate stream taking 12,000 primes.
	primes := make([]int64, 0, 12000)
	for n := int64(2); len(primes) < 12000; n++ {
		if isPrime(n) {
			primes = append(primes, n)
		}
	}

	var fpScan, finitePrimeFold int64
	for i, p := range primes {
		idx := int64(i + 1)
		if idx%3 != 0 {
			v := (p * idx) % modVal
			fpScan = (fpScan + v) % modVal
			finitePrimeFold = (finitePrimeFold + fpScan) % modVal
		}
	}

	// Alternating weighted gap fold matching ML `view(xs)`.
	prev := int64(2)
	sign := int64(1)
	var primeViewChecksum int64
	for _, h := range primes {
		gap := h - prev
		nextAcc := (primeViewChecksum + sign*gap*(gap+1)) % modVal
		if nextAcc < 0 {
			nextAcc += modVal
		}
		primeViewChecksum = nextAcc
		prev = h
		sign = -sign
	}

	// D. Taylor series stream approximations across 1,500 grid points.
	taylorSum := 0.0
	for i := 1; i <= 1500; i++ {
		x := float64(i) / 2000.0
		taylorSum += taylorExp(x, 25) + taylorSin(x, 25)
	}

	// E. Eager array compute kernels over 150,000 elements.
	const n = 150000
	var fusedSum, fusedSum2 int64
	for i := int64(0); i < n; i++ {
		x1 := ((i*37 + 13) % 997) - 498
		if x1 > -250 && x1 < 250 {
			fusedSum += x1
		}
		x2 := ((i*53 + 29) % 1009) - 504
		if x2%3 != 0 {
			fusedSum2 += x2
		}
	}

	var running, prefixModCount int64
	for i := int64(0); i < n; i++ {
		a := (i*19 + 7) % 1009
		b := (i*31 + 11) % 1013
		running += (a * b) % 4093
		if running%11 == 0 {
			prefixModCount++
		}
	}
	prefixLast := running

	// F. NonEmptyList summary buckets.
	absFused1 := fusedSum
	if absFused1 < 0 {
		absFused1 = -absFused1
	}
	absFused2 := fusedSum2
	if absFused2 < 0 {
		absFused2 = -absFused2
	}
	buckets := [9]int64{
		collatzTotalSteps % modVal,
		collatzMaxPeak % modVal,
		fibTribAcc,
		finitePrimeFold,
		primeViewChecksum,
		absFused1 % modVal,
		absFused2 % modVal,
		prefixLast % modVal,
		prefixModCount,
	}
	neHead := buckets[0]
	neMin := buckets[0]
	neMax := buckets[0]
	neXor := buckets[0]
	for _, b := range buckets[1:] {
		if b < neMin {
			neMin = b
		}
		if b > neMax {
			neMax = b
		}
		neXor ^= b
	}
	primeNE := primes[len(primes)-1] - primes[0]

	fmt.Printf("collatz steps=%d maxPeak=%d\n", collatzTotalSteps, collatzMaxPeak)
	fmt.Printf("streams fibTrib=%d primes=%d finiteFold=%d viewHash=%d primeSpan=%d\n",
		fibTribAcc, len(primes), finitePrimeFold, primeViewChecksum, primeNE)
	fmt.Printf("taylor sum=%.6f\n", taylorSum)
	fmt.Printf("kernels fusedSum=%d fusedSum2=%d prefixLast=%d prefixMod11=%d\n",
		fusedSum, fusedSum2, prefixLast, prefixModCount)
	fmt.Printf("nonEmpty head=%d min=%d max=%d xor=%d\n", neHead, neMin, neMax, neXor)
}
