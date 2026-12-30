package refine

import (
	"strings"
	"testing"
)

func TestFastKernelsFusionAndNegative(t *testing.T) {
	code, counts := refineSource(t, `
func kernels(a, b, c, d rt.List[float64], ia, ib rt.List[rt.Int]) (
	rt.List[float64], rt.List[float64], float64, rt.Option[float64], float64, rt.Option[float64], float64, rt.List[rt.Int], rt.List[float64],
) {
	// Complex multiply real & imag -> MulSubFloats / MulAddFloats
	re := rt.ZipWith(rt.ZipWith(a, b, func(x, y float64) float64 { return x * y }), rt.ZipWith(c, d, func(x, y float64) float64 { return x * y }), func(x, y float64) float64 { return x - y })
	im := rt.ZipWith(rt.ZipWith(a, d, func(x, y float64) float64 { return x * y }), rt.ZipWith(c, b, func(x, y float64) float64 { return x * y }), func(x, y float64) float64 { return x + y })
	// Triple dot mean -> MeanMul3Floats
	m3 := rt.Mean(rt.ZipWith(rt.ZipWith(a, b, func(x, y float64) float64 { return x * y }), c, func(x, y float64) float64 { return x * y }))
	// Power spectrum sum -> SumMagSqFloats
	pwr := rt.ZipWith(rt.ZipWith(a, a, func(x, y float64) float64 { return x * y }), rt.ZipWith(b, b, func(x, y float64) float64 { return x * y }), func(x, y float64) float64 { return x + y })
	freqE := rt.SumFloats(pwr)
	// MaxAbsDiffFloats
	errMax := rt.Maximum(rt.ZipWith(a, b, func(x, y float64) float64 { return rt.Abs(x - y) }))
	// Local diff + DotFloats -> SumSqDiffFloats
	diff := rt.ZipWith(a, b, func(x, y float64) float64 { return x - y })
	sqDiff := rt.DotFloats(diff, diff)
	// Local mul + SumFloats -> DotFloats
	d2 := rt.ZipWith(a, c, func(x, y float64) float64 { return x * y })
	dotAC := rt.SumFloats(d2)
	// Checked Int vector Add
	iSum := rt.ZipWith(ia, ib, func(x, y rt.Int) rt.Int { return x.Add(y) })
	// Negative: reversed non-commutative subtraction (y - x) MUST NOT become SubFloats(a, b)!
	revSub := rt.ZipWith(a, b, func(x, y float64) float64 { return y - x })
	return re, im, dotAC, m3, freqE, errMax, sqDiff, iSum, revSub
}
`)
	if counts["fast-kernels"] < 10 {
		t.Fatalf("expected >=10 fast-kernels rewrites, got counts=%v\n%s", counts, code)
	}
	for _, want := range []string{
		"rt.MulSubFloats(a, b, c, d)",
		"rt.MulAddFloats(a, d, c, b)",
		"rt.MeanMul3Floats(a, b, c)",
		"rt.SumMagSqFloats(a, b)",
		"rt.MaxAbsDiffFloats(a, b)",
		"rt.SumSqDiffFloats(a, b)",
		"rt.DotFloats(a, c)",
		"rt.AddInts(ia, ib)",
	} {
		if !strings.Contains(code, want) {
			t.Fatalf("expected %q in refined output:\n%s", want, code)
		}
	}
	// Negative check: `y - x` must remain rt.ZipWith!
	if !strings.Contains(code, "revSub := rt.ZipWith(a, b,") {
		t.Fatalf("reversed non-commutative `y - x` MUST NOT lower to SubFloats(a, b):\n%s", code)
	}
}
