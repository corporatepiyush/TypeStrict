package rt

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSortIntsAgreesWithComparing(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for _, n := range []int{0, 1, 2, 1000, radixFrom - 1, radixFrom, 70000} {
		for _, spread := range []int64{1, 300, 1 << 20, math.MaxInt64} {
			x := make([]Int, n)
			for i := range x {
				x[i] = Int(r.Int64N(spread) - spread/2)
			}
			if n > 2 {
				x[0], x[1] = math.MinInt64, math.MaxInt64
			}
			want := slices.Clone(x)
			slices.Sort(want)
			// as drawn, already sorted, and backwards
			for _, given := range [][]Int{x, slices.Clone(want), reversedInts(want)} {
				got := slices.Clone(given)
				sortInts(got)
				if !slices.Equal(got, want) {
					t.Fatalf("wrong order: %d items spread over %d", n, spread)
				}
			}
		}
	}
}

func reversedInts(x []Int) []Int {
	out := slices.Clone(x)
	slices.Reverse(out)
	return out
}

func TestExtremesAndDot(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for _, n := range []int{1, 3, 4, 5, 9, piece + 7, 3*piece + 1} {
		f := make([]float64, n)
		a, b := make([]int64, n), make([]int64, n)
		for i := range f {
			f[i] = r.Float64() - 0.5
			a[i], b[i] = r.Int64N(2000)-1000, r.Int64N(2000)-1000
		}
		if got := Maximum(ListOf(f...)); got.Value != slices.Max(f) {
			t.Fatal("max", n, got.Value, slices.Max(f))
		}
		if got := Minimum(ListOf(f...)); got.Value != slices.Min(f) {
			t.Fatal("min", n, got.Value, slices.Min(f))
		}
		var dot int64
		for i := range a {
			dot += a[i] * b[i]
		}
		ai, bi := make([]Int, n), make([]Int, n)
		for i := range a {
			ai[i], bi[i] = Int(a[i]), Int(b[i])
		}
		if got := DotInts(ListOf(ai...), ListOf(bi...)); int64(got) != dot {
			t.Fatal("dot", n, got, dot)
		}
		f[n/2] = math.NaN()
		if !math.IsNaN(Maximum(ListOf(f...)).Value) || !math.IsNaN(Minimum(ListOf(f...)).Value) {
			t.Fatal("a NaN among them must show", n)
		}
	}
}

// Both ways `sorted` goes: one piece, and pieces merged. The list given stays as it was.
func TestSortedNumbers(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for _, n := range []int{0, 1, 2, 17, 300, piece - 1, piece, piece + 1, 3*piece + 1} {
		ints, floats := make([]Int, n), make([]float64, n)
		for i := range n {
			ints[i], floats[i] = Int(r.Int64N(1000)-500), r.Float64()-0.5
		}
		before := slices.Clone(ints)
		if got := SortedNumbers(ListOf(ints...)).Items; !slices.Equal(got, slices.Sorted(slices.Values(before))) {
			t.Fatal("ints", n)
		}
		if !slices.Equal(ints, before) {
			t.Fatal("the list given was changed", n)
		}
		if got := SortedNumbers(ListOf(floats...)).Items; !slices.Equal(got, slices.Sorted(slices.Values(floats))) {
			t.Fatal("floats", n)
		}
	}
}
