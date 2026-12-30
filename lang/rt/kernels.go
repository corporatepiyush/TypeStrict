// Compute kernels: flat slices and straight loops, shared out over the processors when there
// is enough to be worth it.
package rt

import (
	"cmp"
	"math"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

const piece = 1 << 15 // the unit of work; sums are added piece by piece, always in order

const maxElements = 1 << 27

// pieces calls work once for each piece of n items. A trap inside a worker is raised again
// in the caller, where it can be handled like any other.
func pieces(n int, work func(index, from, to int)) {
	count := (n + piece - 1) / piece
	run := func(i int) { work(i, i*piece, min(n, (i+1)*piece)) }
	workers := min(runtime.GOMAXPROCS(0), count)
	if workers <= 1 {
		for i := range count {
			run(i)
		}
		return
	}
	var next atomic.Int64
	var failed atomic.Pointer[any] // the first failure; a Value would refuse a second type
	var all sync.WaitGroup
	for range workers {
		all.Go(func() {
			defer func() {
				if why := recover(); why != nil {
					failed.CompareAndSwap(nil, &why)
				}
			}()
			for i := int(next.Add(1)) - 1; i < count && failed.Load() == nil; i = int(next.Add(1)) - 1 {
				run(i)
			}
		})
	}
	all.Wait()
	if why := failed.Load(); why != nil {
		panic(*why)
	}
}

// reduce folds each piece and then the pieces.
func reduce[A any](n int, each func(from, to int) A, join func(A, A) A) A {
	if 0 < n && n <= piece {
		return each(0, n) // one piece: nothing to hand out or to join
	}
	parts := make([]A, (n+piece-1)/piece)
	pieces(n, func(i, from, to int) { parts[i] = each(from, to) })
	var out A
	for i, p := range parts {
		if i == 0 {
			out = p
		} else {
			out = join(out, p)
		}
	}
	return out
}

// build fills a new slice by index, in parallel when it is long.
func build[T any](n int, at func(i int) T) []T {
	out := make([]T, n)
	if n <= piece {
		for i := range out {
			out[i] = at(i)
		}
		return out
	}
	pieces(n, func(_, from, to int) {
		for i := from; i < to; i++ {
			out[i] = at(i)
		}
	})
	return out
}

// alike requires two arrays of one length.
func alike[T any](a, b []T) int {
	if len(a) != len(b) {
		Trap("the two arrays have different lengths")
	}
	return len(a)
}

// SortedOwned is SortedNumbers for a list nothing else will read: its own array is used.
func SortedOwned[T cmp.Ordered](l List[T]) List[T] { return List[T]{Items: sortHere(l.Items)} }

// sortAll sorts a copy, leaving the list given as it was.
func sortAll[T cmp.Ordered](in []T) []T { return sortHere(slices.Clone(in)) }

// sortHere sorts the pieces side by side and then merges them in pairs; what it returns may
// be the array given or the other one the merging used.
func sortHere[T cmp.Ordered](out []T) []T {
	if len(out) <= piece {
		// a short list costs a copy and a sort, and none of what sharing it out needs
		if !sortPlain(out) {
			slices.Sort(out)
		}
		return out
	}
	return mergeSorted(out)
}

// mergeSorted sorts pieces on every core and merges them, for long lists only.
func mergeSorted[T cmp.Ordered](out []T) []T {
	pieces(len(out), func(_, from, to int) {
		if whole, ok := any(out[from:to]).([]Int); ok {
			sortInts(whole)
		} else {
			slices.Sort(out[from:to])
		}
	})
	// for integers the second array is borrowed, and whichever is not returned goes back
	var spare, borrowed []T
	if ints, ok := any(out).([]Int); ok {
		borrowed = any(intScratch.get(len(ints))).([]T)
		spare = borrowed
	} else {
		spare = make([]T, len(out))
	}
	for width := piece; width < len(out); width *= 2 {
		var all sync.WaitGroup
		for from := 0; from < len(out); from += 2 * width {
			all.Go(func() {
				mid, to := min(from+width, len(out)), min(from+2*width, len(out))
				i, j := from, mid
				for k := from; k < to; k++ {
					if j >= to || i < mid && !cmp.Less(out[j], out[i]) {
						spare[k], i = out[i], i+1
					} else {
						spare[k], j = out[j], j+1
					}
				}
			})
		}
		all.Wait()
		out, spare = spare, out
	}
	if borrowed != nil {
		if len(out) > 0 && &out[0] == &borrowed[0] {
			copy(spare, out) // the result must not be the borrowed one
			out, spare = spare, out
		}
		intScratch.put(any(spare).([]Int))
	}
	return out
}

// cut slices with bounds clamped to what exists.
func cut[T any](a []T, from, to Int) []T {
	n := Int(len(a))
	from = max(0, min(from, n))
	return a[from:max(from, min(to, n))]
}

// dot is the inner product, unrolled four ways so the processor overlaps the additions.
func dot(x, y []float64) float64 {
	y = y[:len(x)]
	var s0, s1, s2, s3 float64
	i := 0
	for ; i+4 <= len(x); i += 4 {
		a, b := x[i:i+4:i+4], y[i:i+4:i+4]
		s0 += a[0] * b[0]
		s1 += a[1] * b[1]
		s2 += a[2] * b[2]
		s3 += a[3] * b[3]
	}
	for ; i < len(x); i++ {
		s0 += x[i] * y[i]
	}
	return (s0 + s1) + (s2 + s3)
}

// total sums floats, unrolled the same way.
func total(x []float64) float64 {
	var s0, s1, s2, s3 float64
	i := 0
	for ; i+4 <= len(x); i += 4 {
		a := x[i : i+4 : i+4]
		s0 += a[0]
		s1 += a[1]
		s2 += a[2]
		s3 += a[3]
	}
	for ; i < len(x); i++ {
		s0 += x[i]
	}
	return (s0 + s1) + (s2 + s3)
}

// plus adds two partial sums.
func plus(a, b float64) float64 { return a + b }

// highest and lowest compare four at a time with the built-in operations: passing the
// comparison as a function made these some forty times slower. A NaN among floats shows.
func highest[T cmp.Ordered](v []T) T {
	a, b, c, d := v[0], v[0], v[0], v[0]
	i := 0
	for ; i+4 <= len(v); i += 4 {
		s := v[i : i+4 : i+4]
		a, b, c, d = max(a, s[0]), max(b, s[1]), max(c, s[2]), max(d, s[3])
	}
	for ; i < len(v); i++ {
		a = max(a, v[i])
	}
	return max(a, b, c, d)
}

// lowest and highest scan four at a time.
func lowest[T cmp.Ordered](v []T) T {
	a, b, c, d := v[0], v[0], v[0], v[0]
	i := 0
	for ; i+4 <= len(v); i += 4 {
		s := v[i : i+4 : i+4]
		a, b, c, d = min(a, s[0]), min(b, s[1]), min(c, s[2]), min(d, s[3])
	}
	for ; i < len(v); i++ {
		a = min(a, v[i])
	}
	return min(a, b, c, d)
}

// extreme finds a minimum or maximum, none for an empty list.
func extreme[T cmp.Ordered](v []T, pick func([]T) T) Option[T] {
	if len(v) == 0 {
		return None[T]()
	}
	return Some(reduce(len(v), func(from, to int) T { return pick(v[from:to]) },
		func(a, b T) T { return pick([]T{a, b}) }))
}

// ---- the kernels behind the methods of lists ----

// SumFloats sums piece by piece in a fixed order, so the result does not depend on the cores.
func SumFloats(l List[float64]) float64 {
	v := l.Items
	if len(v) <= piece {
		return total(v)
	}
	return reduce(len(v), func(from, to int) float64 { return total(v[from:to]) }, plus)
}

// FloatSum adds floats one at a time in the order SumFloats does: four lanes in each piece,
// then the pieces. A fused loop uses it, so that fusing changes no bits of the answer.
type FloatSum struct {
	lane, held   [4]float64
	n, seen      int
	total        float64
	anyPieceDone bool
}

// Add takes the next item.
func (f *FloatSum) Add(x float64) {
	f.held[f.n] = x
	if f.n++; f.n == 4 {
		f.lane[0] += f.held[0]
		f.lane[1] += f.held[1]
		f.lane[2] += f.held[2]
		f.lane[3] += f.held[3]
		f.n = 0
	}
	if f.seen++; f.seen == piece {
		f.close()
	}
}

// close ends a piece and joins it to those before.
func (f *FloatSum) close() {
	s0 := f.lane[0]
	for _, x := range f.held[:f.n] {
		s0 += x
	}
	sum := (s0 + f.lane[1]) + (f.lane[2] + f.lane[3])
	if f.anyPieceDone {
		sum = f.total + sum
	}
	f.total, f.anyPieceDone = sum, true
	f.lane, f.n, f.seen = [4]float64{}, 0, 0
}

// Value is the sum of everything added; nothing may be added after it.
func (f *FloatSum) Value() float64 {
	if f.seen > 0 || !f.anyPieceDone {
		f.close()
	}
	return f.total
}

// addChecked adds two partial integer sums, stopping on overflow.
// IntSum is an exact integer total, so the order of adding cannot decide whether it traps.
type IntSum struct {
	low   Int
	wraps int64 // the total is low + wraps × 2^64
}

// Add takes one more number; the count of wraps changes only in the rare case that low does.
func (s *IntSum) Add(x Int) {
	t := s.low + x
	if (s.low^t)&(x^t) < 0 {
		s.wraps += 1 | int64(x>>63)
	}
	s.low = t
}

// join adds two partial sums, as pieces of one long list are.
func (s IntSum) join(t IntSum) IntSum {
	s.Add(t.low)
	s.wraps += t.wraps
	return s
}

// Value is the total, or a trap where the whole of it does not fit.
func (s IntSum) Value() Int {
	if s.wraps != 0 {
		panic(overflowInAdd)
	}
	return s.low
}

// Total is the sum a fused loop made: its low half, unless the whole does not fit.
func Total(low, wraps Int) Int { return IntSum{low, int64(wraps)}.Value() }

// SumInts sums integers; it traps when the total does not fit.
func SumInts(l List[Int]) Int {
	v := l.Items
	sumSlice := func(xs []Int) IntSum {
		// add without a branch, noting any wrap; only then is the piece added again, counting them
		var s, wrapped Int
		for _, x := range xs {
			t := s + x
			wrapped |= (s ^ t) & (x ^ t)
			s = t
		}
		if wrapped >= 0 {
			return IntSum{low: s}
		}
		var exact IntSum
		for _, x := range xs {
			exact.Add(x)
		}
		return exact
	}
	if len(v) <= piece {
		return sumSlice(v).Value()
	}
	return reduce(len(v), func(from, to int) IntSum { return sumSlice(v[from:to]) }, IntSum.join).Value()
}

// DotFloats and DotInts multiply and add in one pass, with no list of the products between.
func DotFloats(a, b List[float64]) float64 {
	n := min(len(a.Items), len(b.Items))
	if n <= piece {
		return dot(a.Items[:n], b.Items[:n])
	}
	return reduce(n, func(from, to int) float64 { return dot(a.Items[from:to], b.Items[from:to]) }, plus)
}

// DotInts is the kernel behind `zipWith(x * y).sum()`.
func DotInts(a, b List[Int]) Int {
	n := min(len(a.Items), len(b.Items))
	dotSlice := func(x, y []Int) IntSum {
		y = y[:len(x)]
		var s IntSum
		for i, v := range x {
			s.Add(v.Mul(y[i]))
		}
		return s
	}
	if n <= piece {
		return dotSlice(a.Items[:n], b.Items[:n]).Value()
	}
	return reduce(n, func(from, to int) IntSum { return dotSlice(a.Items[from:to], b.Items[from:to]) }, IntSum.join).Value()
}

// Minimum and Maximum of a list, avoiding closure allocation on short/medium slices.
func Minimum[T cmp.Ordered](l List[T]) Option[T] {
	if len(l.Items) == 0 {
		return None[T]()
	}
	if len(l.Items) <= piece {
		return Some(lowest(l.Items))
	}
	return extreme(l.Items, lowest[T])
}

func Maximum[T cmp.Ordered](l List[T]) Option[T] {
	if len(l.Items) == 0 {
		return None[T]()
	}
	if len(l.Items) <= piece {
		return Some(highest(l.Items))
	}
	return extreme(l.Items, highest[T])
}

// Mean is none for an empty list.
func Mean(l List[float64]) Option[float64] {
	if len(l.Items) == 0 {
		return None[float64]()
	}
	return Some(SumFloats(l) / float64(len(l.Items)))
}

// SortedNumbers sorts in pieces side by side and merges them.
func SortedNumbers[T cmp.Ordered](l List[T]) List[T] { return List[T]{Items: sortAll(l.Items)} }

// RunningSumFloats gives every prefix total.
func RunningSumFloats(l List[float64]) List[float64] {
	out := make([]float64, len(l.Items))
	sum := 0.0
	for i, x := range l.Items {
		sum += x
		out[i] = sum
	}
	return List[float64]{Items: out}
}

// RunningSumInts gives every prefix total, checking overflow.
func RunningSumInts(l List[Int]) List[Int] {
	out := make([]Int, len(l.Items))
	var sum Int
	for i, x := range l.Items {
		sum = sum.Add(x)
		out[i] = sum
	}
	return List[Int]{Items: out}
}

// ZipWith combines two lists item by item, parallelized across cores when large.
// Because TypeStrict guarantees `join` is pure, splitting across disjoint output ranges
// is race-free and preserves exact trap semantics via `pieces`.
func ZipWith[A, B, R any](a List[A], b List[B], join func(A, B) R) List[R] {
	n := min(len(a.Items), len(b.Items))
	out := make([]R, n)
	if n <= piece {
		ai, bi := a.Items[:n], b.Items[:n]
		for i := range out {
			out[i] = join(ai[i], bi[i])
		}
		return List[R]{Items: out}
	}
	pieces(n, func(_, from, to int) {
		z := out[from:to]
		ai := a.Items[from:to][:len(z)]
		bi := b.Items[from:to][:len(z)]
		for i := range z {
			z[i] = join(ai[i], bi[i])
		}
	})
	return List[R]{Items: out}
}

// ---- Specialized zero-closure 4x-unrolled multi-core vector compute kernels ----
// Stage 2 (`refine/kernels.go`) automatically lowers idiomatic TypeStrict `zipWith`,
// fused `zipWith(...).sum()`, and complex-product expressions into these kernels with
// zero surface-language changes and exact IEEE-754 / overflow parity.

// AddFloats computes element-wise `a[i] + b[i]` with 4x unrolling and zero closure overhead.
func AddFloats(a, b List[float64]) List[float64] {
	n := min(len(a.Items), len(b.Items))
	out := make([]float64, n)
	run := func(from, to int) {
		z := out[from:to]
		x := a.Items[from:to][:len(z)]
		y := b.Items[from:to][:len(z)]
		i := 0
		for ; i+4 <= len(z); i += 4 {
			zs, xs, ys := z[i:i+4:i+4], x[i:i+4:i+4], y[i:i+4:i+4]
			zs[0] = xs[0] + ys[0]
			zs[1] = xs[1] + ys[1]
			zs[2] = xs[2] + ys[2]
			zs[3] = xs[3] + ys[3]
		}
		for ; i < len(z); i++ {
			z[i] = x[i] + y[i]
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[float64]{Items: out}
}

// SubFloats computes element-wise `a[i] - b[i]` with 4x unrolling and zero closure overhead.
func SubFloats(a, b List[float64]) List[float64] {
	n := min(len(a.Items), len(b.Items))
	out := make([]float64, n)
	run := func(from, to int) {
		z := out[from:to]
		x := a.Items[from:to][:len(z)]
		y := b.Items[from:to][:len(z)]
		i := 0
		for ; i+4 <= len(z); i += 4 {
			zs, xs, ys := z[i:i+4:i+4], x[i:i+4:i+4], y[i:i+4:i+4]
			zs[0] = xs[0] - ys[0]
			zs[1] = xs[1] - ys[1]
			zs[2] = xs[2] - ys[2]
			zs[3] = xs[3] - ys[3]
		}
		for ; i < len(z); i++ {
			z[i] = x[i] - y[i]
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[float64]{Items: out}
}

// MulFloats computes element-wise `a[i] * b[i]` with 4x unrolling and zero closure overhead.
func MulFloats(a, b List[float64]) List[float64] {
	n := min(len(a.Items), len(b.Items))
	out := make([]float64, n)
	run := func(from, to int) {
		z := out[from:to]
		x := a.Items[from:to][:len(z)]
		y := b.Items[from:to][:len(z)]
		i := 0
		for ; i+4 <= len(z); i += 4 {
			zs, xs, ys := z[i:i+4:i+4], x[i:i+4:i+4], y[i:i+4:i+4]
			zs[0] = xs[0] * ys[0]
			zs[1] = xs[1] * ys[1]
			zs[2] = xs[2] * ys[2]
			zs[3] = xs[3] * ys[3]
		}
		for ; i < len(z); i++ {
			z[i] = x[i] * y[i]
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[float64]{Items: out}
}

// DivFloats computes element-wise `Quotient(a[i], b[i])` with 4x unrolling.
func DivFloats(a, b List[float64]) List[float64] {
	n := min(len(a.Items), len(b.Items))
	out := make([]float64, n)
	run := func(from, to int) {
		z := out[from:to]
		x := a.Items[from:to][:len(z)]
		y := b.Items[from:to][:len(z)]
		for i := range z {
			z[i] = Quotient(x[i], y[i])
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[float64]{Items: out}
}

// MulAddFloats computes element-wise `(a[i] * b[i]) + (c[i] * d[i])` in a single pass
// (eliminating 2 intermediate slices in complex multiplication and power spectra).
// Products are computed separately before addition so IEEE-754 rounding matches separate passes.
func MulAddFloats(a, b, c, d List[float64]) List[float64] {
	n := min(min(len(a.Items), len(b.Items)), min(len(c.Items), len(d.Items)))
	out := make([]float64, n)
	run := func(from, to int) {
		z := out[from:to]
		ax := a.Items[from:to][:len(z)]
		bx := b.Items[from:to][:len(z)]
		cx := c.Items[from:to][:len(z)]
		dx := d.Items[from:to][:len(z)]
		i := 0
		for ; i+4 <= len(z); i += 4 {
			zs := z[i : i+4 : i+4]
			as, bs, cs, ds := ax[i:i+4:i+4], bx[i:i+4:i+4], cx[i:i+4:i+4], dx[i:i+4:i+4]
			zs[0] = float64(as[0]*bs[0]) + float64(cs[0]*ds[0])
			zs[1] = float64(as[1]*bs[1]) + float64(cs[1]*ds[1])
			zs[2] = float64(as[2]*bs[2]) + float64(cs[2]*ds[2])
			zs[3] = float64(as[3]*bs[3]) + float64(cs[3]*ds[3])
		}
		for ; i < len(z); i++ {
			z[i] = float64(ax[i]*bx[i]) + float64(cx[i]*dx[i])
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[float64]{Items: out}
}

// MulSubFloats computes element-wise `(a[i] * b[i]) - (c[i] * d[i])` in a single pass.
func MulSubFloats(a, b, c, d List[float64]) List[float64] {
	n := min(min(len(a.Items), len(b.Items)), min(len(c.Items), len(d.Items)))
	out := make([]float64, n)
	run := func(from, to int) {
		z := out[from:to]
		ax := a.Items[from:to][:len(z)]
		bx := b.Items[from:to][:len(z)]
		cx := c.Items[from:to][:len(z)]
		dx := d.Items[from:to][:len(z)]
		i := 0
		for ; i+4 <= len(z); i += 4 {
			zs := z[i : i+4 : i+4]
			as, bs, cs, ds := ax[i:i+4:i+4], bx[i:i+4:i+4], cx[i:i+4:i+4], dx[i:i+4:i+4]
			zs[0] = float64(as[0]*bs[0]) - float64(cs[0]*ds[0])
			zs[1] = float64(as[1]*bs[1]) - float64(cs[1]*ds[1])
			zs[2] = float64(as[2]*bs[2]) - float64(cs[2]*ds[2])
			zs[3] = float64(as[3]*bs[3]) - float64(cs[3]*ds[3])
		}
		for ; i < len(z); i++ {
			z[i] = float64(ax[i]*bx[i]) - float64(cx[i]*dx[i])
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[float64]{Items: out}
}

// SumMul3Floats computes `SumFloats(MulFloats(MulFloats(a, b), c))` in one zero-alloc pass,
// preserving exact 4-lane piece-order IEEE-754 summation.
func SumMul3Floats(a, b, c List[float64]) float64 {
	n := min(min(len(a.Items), len(b.Items)), len(c.Items))
	sumChunk := func(x, y, z []float64) float64 {
		y, z = y[:len(x)], z[:len(x)]
		var s0, s1, s2, s3 float64
		i := 0
		for ; i+4 <= len(x); i += 4 {
			xs, ys, zs := x[i:i+4:i+4], y[i:i+4:i+4], z[i:i+4:i+4]
			s0 += (xs[0] * ys[0]) * zs[0]
			s1 += (xs[1] * ys[1]) * zs[1]
			s2 += (xs[2] * ys[2]) * zs[2]
			s3 += (xs[3] * ys[3]) * zs[3]
		}
		for ; i < len(x); i++ {
			s0 += (x[i] * y[i]) * z[i]
		}
		return (s0 + s1) + (s2 + s3)
	}
	if n <= piece {
		return sumChunk(a.Items[:n], b.Items[:n], c.Items[:n])
	}
	return reduce(n, func(from, to int) float64 { return sumChunk(a.Items[from:to], b.Items[from:to], c.Items[from:to]) }, plus)
}

// MeanMul3Floats computes `Mean(MulFloats(MulFloats(a, b), c))` with zero intermediate slices.
func MeanMul3Floats(a, b, c List[float64]) Option[float64] {
	n := min(min(len(a.Items), len(b.Items)), len(c.Items))
	if n == 0 {
		return None[float64]()
	}
	return Some(SumMul3Floats(a, b, c) / float64(n))
}

// SumMagSqFloats computes `SumFloats(MulAddFloats(a, a, b, b))` in one zero-alloc pass.
func SumMagSqFloats(a, b List[float64]) float64 {
	n := min(len(a.Items), len(b.Items))
	sumChunk := func(x, y []float64) float64 {
		y = y[:len(x)]
		var s0, s1, s2, s3 float64
		i := 0
		for ; i+4 <= len(x); i += 4 {
			xs, ys := x[i:i+4:i+4], y[i:i+4:i+4]
			s0 += float64(xs[0]*xs[0]) + float64(ys[0]*ys[0])
			s1 += float64(xs[1]*xs[1]) + float64(ys[1]*ys[1])
			s2 += float64(xs[2]*xs[2]) + float64(ys[2]*ys[2])
			s3 += float64(xs[3]*xs[3]) + float64(ys[3]*ys[3])
		}
		for ; i < len(x); i++ {
			s0 += float64(x[i]*x[i]) + float64(y[i]*y[i])
		}
		return (s0 + s1) + (s2 + s3)
	}
	if n <= piece {
		return sumChunk(a.Items[:n], b.Items[:n])
	}
	return reduce(n, func(from, to int) float64 { return sumChunk(a.Items[from:to], b.Items[from:to]) }, plus)
}

// SumSqDiffFloats computes `DotFloats(SubFloats(a, b), SubFloats(a, b))` in one zero-alloc pass.
func SumSqDiffFloats(a, b List[float64]) float64 {
	n := min(len(a.Items), len(b.Items))
	sumChunk := func(x, y []float64) float64 {
		y = y[:len(x)]
		var s0, s1, s2, s3 float64
		i := 0
		for ; i+4 <= len(x); i += 4 {
			xs, ys := x[i:i+4:i+4], y[i:i+4:i+4]
			d0, d1, d2, d3 := xs[0]-ys[0], xs[1]-ys[1], xs[2]-ys[2], xs[3]-ys[3]
			s0 += d0 * d0
			s1 += d1 * d1
			s2 += d2 * d2
			s3 += d3 * d3
		}
		for ; i < len(x); i++ {
			d := x[i] - y[i]
			s0 += d * d
		}
		return (s0 + s1) + (s2 + s3)
	}
	if n <= piece {
		return sumChunk(a.Items[:n], b.Items[:n])
	}
	return reduce(n, func(from, to int) float64 { return sumChunk(a.Items[from:to], b.Items[from:to]) }, plus)
}

// MaxAbsDiffFloats computes `Maximum(ZipWith(a, b, |x-y|))` in one zero-alloc pass.
func MaxAbsDiffFloats(a, b List[float64]) Option[float64] {
	n := min(len(a.Items), len(b.Items))
	if n == 0 {
		return None[float64]()
	}
	maxChunk := func(x, y []float64) float64 {
		y = y[:len(x)]
		m0 := math.Abs(x[0] - y[0])
		m1, m2, m3 := m0, m0, m0
		i := 0
		for ; i+4 <= len(x); i += 4 {
			xs, ys := x[i:i+4:i+4], y[i:i+4:i+4]
			m0 = max(m0, math.Abs(xs[0]-ys[0]))
			m1 = max(m1, math.Abs(xs[1]-ys[1]))
			m2 = max(m2, math.Abs(xs[2]-ys[2]))
			m3 = max(m3, math.Abs(xs[3]-ys[3]))
		}
		for ; i < len(x); i++ {
			m0 = max(m0, math.Abs(x[i]-y[i]))
		}
		return max(m0, m1, m2, m3)
	}
	if n <= piece {
		return Some(maxChunk(a.Items[:n], b.Items[:n]))
	}
	return Some(reduce(n, func(from, to int) float64 { return maxChunk(a.Items[from:to], b.Items[from:to]) }, func(x, y float64) float64 { return max(x, y) }))
}

// AddInts, SubInts, MulInts are zero-closure checked integer vector kernels.
func AddInts(a, b List[Int]) List[Int] {
	n := min(len(a.Items), len(b.Items))
	out := make([]Int, n)
	run := func(from, to int) {
		z := out[from:to]
		x := a.Items[from:to][:len(z)]
		y := b.Items[from:to][:len(z)]
		var wrapped Int
		for i := range z {
			t := x[i] + y[i]
			wrapped |= (x[i] ^ t) & (y[i] ^ t)
			z[i] = t
		}
		if wrapped < 0 {
			panic(overflowInAdd)
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[Int]{Items: out}
}

func SubInts(a, b List[Int]) List[Int] {
	n := min(len(a.Items), len(b.Items))
	out := make([]Int, n)
	run := func(from, to int) {
		z := out[from:to]
		x := a.Items[from:to][:len(z)]
		y := b.Items[from:to][:len(z)]
		var wrapped Int
		for i := range z {
			t := x[i] - y[i]
			wrapped |= (x[i] ^ y[i]) & (x[i] ^ t)
			z[i] = t
		}
		if wrapped < 0 {
			panic(overflowInSub)
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[Int]{Items: out}
}

func MulInts(a, b List[Int]) List[Int] {
	n := min(len(a.Items), len(b.Items))
	out := make([]Int, n)
	run := func(from, to int) {
		z := out[from:to]
		x := a.Items[from:to][:len(z)]
		y := b.Items[from:to][:len(z)]
		for i := range z {
			z[i] = x[i].Mul(y[i])
		}
	}
	if n <= piece {
		run(0, n)
	} else {
		pieces(n, func(_, from, to int) { run(from, to) })
	}
	return List[Int]{Items: out}
}

// Histogram counts values into equal bins, guarding subnormal width underflow (`RT12`).
func Histogram(l List[float64], low, high float64, bins Int) List[Int] {
	if !(low < high) || math.IsInf(low, 0) || math.IsInf(high, 0) || bins <= 0 || bins > 1<<20 {
		Trap("a histogram needs low < high and at most 1,048,576 bins")
	}
	v := l.Items
	width := (high - low) / float64(bins)
	at := func(x float64) int {
		if width == 0 {
			return 0
		}
		return max(0, min(int((x-low)/width), int(bins)-1))
	}
	if math.IsInf(high-low, 1) { // divide first: the difference itself does not fit
		width = high/float64(bins) - low/float64(bins)
		at = func(x float64) int {
			if width == 0 {
				return 0
			}
			return max(0, min(int(x/width-low/width), int(bins)-1))
		}
	}
	// one array of counts for each worker, not for each piece
	var lock sync.Mutex
	var free, all [][]Int
	pieces(len(v), func(_, from, to int) {
		lock.Lock()
		var out []Int
		if n := len(free); n > 0 {
			out, free = free[n-1], free[:n-1]
		} else {
			out = make([]Int, bins)
			all = append(all, out)
		}
		lock.Unlock()
		for _, x := range v[from:to] {
			if x >= low && x < high {
				out[at(x)]++
			}
		}
		lock.Lock()
		free = append(free, out)
		lock.Unlock()
	})
	var counts []Int
	if len(all) == 0 {
		counts = make([]Int, bins)
	} else {
		counts = all[0]
		for _, more := range all[1:] {
			for i := range counts {
				counts[i] += more[i]
			}
		}
	}
	return List[Int]{Items: counts}
}

// Grid is a matrix in one flat slice, for numeric work without pointer chasing.
type Grid struct {
	rows, columns int
	v             []float64
}

// GridOf builds a grid from a function of the position.
func GridOf(rows, columns float64, at func(Int, Int) float64) Grid {
	r, c := int(rows), int(columns)
	if float64(r) != rows || float64(c) != columns || r < 0 || c < 0 || r > 1<<14 || c > 1<<14 {
		Trap("a grid has whole dimensions up to 16,384")
	}
	return Grid{r, c, build(r*c, func(i int) float64 { return at(Int(i/c), Int(i%c)) })}
}

// At is one element, or none outside the grid.
func (g Grid) At(row, column Int) Option[float64] {
	if row < 0 || column < 0 || row >= Int(g.rows) || column >= Int(g.columns) {
		return None[float64]()
	}
	return Some(g.v[int(row)*g.columns+int(column)])
}

// Mul walks both operands along their rows using a cache-blocked 4-row × 4-col unrolled
// micro-kernel so FP pipelines stay saturated, and distributes rows across cores only when
// total FLOPs justify goroutine wake-up (~2M+ multiply-adds, avoiding OS sync overhead on
// medium 128×128 grids).
func (a Grid) Mul(b Grid) Grid {
	if a.columns != b.rows {
		Trap("grid shapes do not multiply")
	}
	const block = 64
	out := make([]float64, a.rows*b.columns)
	bc := b.columns
	ac := a.columns
	rowsOf := func(from, to int) {
		for low := 0; low < ac; low += block {
			kEnd := min(low+block, ac)
			i := from
			// 4-row × 4-col unrolled inner kernel: keeps 4 A scalars and 4 B loads moving
			// across 16 independent FMA chains per inner iteration.
			for ; i+4 <= to; i += 4 {
				o0 := out[(i+0)*bc : (i+1)*bc]
				o1 := out[(i+1)*bc : (i+2)*bc]
				o2 := out[(i+2)*bc : (i+3)*bc]
				o3 := out[(i+3)*bc : (i+4)*bc]
				a0 := a.v[(i+0)*ac:]
				a1 := a.v[(i+1)*ac:]
				a2 := a.v[(i+2)*ac:]
				a3 := a.v[(i+3)*ac:]
				for k := low; k < kEnd; k++ {
					x0, x1, x2, x3 := a0[k], a1[k], a2[k], a3[k]
					y := b.v[k*bc : k*bc+bc]
					j := 0
					for ; j+4 <= bc; j += 4 {
						ys := y[j : j+4 : j+4]
						y0, y1, y2, y3 := ys[0], ys[1], ys[2], ys[3]
						z0 := o0[j : j+4 : j+4]
						z0[0] += x0 * y0
						z0[1] += x0 * y1
						z0[2] += x0 * y2
						z0[3] += x0 * y3
						z1 := o1[j : j+4 : j+4]
						z1[0] += x1 * y0
						z1[1] += x1 * y1
						z1[2] += x1 * y2
						z1[3] += x1 * y3
						z2 := o2[j : j+4 : j+4]
						z2[0] += x2 * y0
						z2[1] += x2 * y1
						z2[2] += x2 * y2
						z2[3] += x2 * y3
						z3 := o3[j : j+4 : j+4]
						z3[0] += x3 * y0
						z3[1] += x3 * y1
						z3[2] += x3 * y2
						z3[3] += x3 * y3
					}
					for ; j < bc; j++ {
						yj := y[j]
						o0[j] += x0 * yj
						o1[j] += x1 * yj
						o2[j] += x2 * yj
						o3[j] += x3 * yj
					}
				}
			}
			for ; i < to; i++ {
				o := out[i*bc : (i+1)*bc]
				ai := a.v[i*ac:]
				for k := low; k < kEnd; k++ {
					x := ai[k]
					y := b.v[k*bc : k*bc+bc]
					j := 0
					for ; j+4 <= bc; j += 4 {
						ys := y[j : j+4 : j+4]
						zs := o[j : j+4 : j+4]
						zs[0] += x * ys[0]
						zs[1] += x * ys[1]
						zs[2] += x * ys[2]
						zs[3] += x * ys[3]
					}
					for ; j < bc; j++ {
						o[j] += x * y[j]
					}
				}
			}
		}
	}
	flops := a.rows * ac * bc
	workers := runtime.GOMAXPROCS(0)
	if flops <= 1<<21 {
		workers = 1
	} else if flops <= 1<<23 {
		workers = min(workers, 4)
	}
	if workers <= 1 {
		rowsOf(0, a.rows)
		return Grid{a.rows, bc, out}
	}
	var all sync.WaitGroup
	share := (a.rows + workers - 1) / workers
	for from := 0; from < a.rows; from += share {
		all.Go(func() { rowsOf(from, min(a.rows, from+share)) })
	}
	all.Wait()
	return Grid{a.rows, bc, out}
}

// Plus adds element by element, unrolled 4 ways.
func (a Grid) Plus(b Grid) Grid {
	alike(a.v, b.v)
	out := make([]float64, len(a.v))
	run := func(from, to int) {
		z := out[from:to]
		x, y := a.v[from:to][:len(z)], b.v[from:to][:len(z)]
		i := 0
		for ; i+4 <= len(z); i += 4 {
			zs, xs, ys := z[i:i+4:i+4], x[i:i+4:i+4], y[i:i+4:i+4]
			zs[0] = xs[0] + ys[0]
			zs[1] = xs[1] + ys[1]
			zs[2] = xs[2] + ys[2]
			zs[3] = xs[3] + ys[3]
		}
		for ; i < len(z); i++ {
			z[i] = x[i] + y[i]
		}
	}
	if len(out) <= piece {
		run(0, len(out))
	} else {
		pieces(len(out), func(_, from, to int) { run(from, to) })
	}
	return Grid{a.rows, a.columns, out}
}

// Transposed works in small blocks, so both matrices stay in cache.
func (g Grid) Transposed() Grid {
	out := make([]float64, len(g.v))
	const block = 32
	for i := 0; i < g.rows; i += block {
		for j := 0; j < g.columns; j += block {
			for r := i; r < min(i+block, g.rows); r++ {
				for c := j; c < min(j+block, g.columns); c++ {
					out[c*g.rows+r] = g.v[r*g.columns+c]
				}
			}
		}
	}
	return Grid{g.columns, g.rows, out}
}

// Sum and Cells expose the elements to the list kernels.
func (g Grid) Sum() float64         { return SumFloats(g.Cells()) }
func (g Grid) Cells() List[float64] { return List[float64]{Items: g.v} }
