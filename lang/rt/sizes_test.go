package rt

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// sized is everything every integer type offers.
type sized[T any] interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
	Add(T) T
	Sub(T) T
	Mul(T) T
	Div(T) T
	Rem(T) T
	AddChecked(T) Option[T]
	SubChecked(T) Option[T]
	MulChecked(T) Option[T]
	AddWrapping(T) T
	SubWrapping(T) T
	MulWrapping(T) T
	And(T) T
	Or(T) T
	Xor(T) T
	Not() T
	ShiftLeft(Int) T
	ShiftRight(Int) T
	RotateLeft(Int) T
	RotateRight(Int) T
	OnesCount() Int
	Min(T) T
	Max(T) T
	Abs() T
	Eq(T) bool
	Lt(T) bool
	Le(T) bool
	Gt(T) bool
	Ge(T) bool
	NonZero() Option[T]
	Natural() Option[T]
	Positive() Option[T]
	Show() string
	ToByte() U8
	ToU16() U16
	ToU32() U32
	ToU64() U64
	ToI8() I8
	ToI16() I16
	ToI32() I32
	ToInt() Int
}

// trapped runs f and reports whether it stopped the program.
func trapped(f func()) (stopped bool) {
	defer func() { stopped = recover() != nil }()
	f()
	return false
}

// everySize holds one integer type to arbitrary-precision arithmetic, at its edges and at random.
func everySize[T sized[T]](t *testing.T, name string, width uint, signed bool) {
	one := big.NewInt(1)
	span := new(big.Int).Lsh(one, width)
	low, high := new(big.Int), new(big.Int).Sub(span, one)
	if signed {
		high.Rsh(high, 1)
		low.Neg(new(big.Int).Add(high, one))
	}
	// exact is the mathematical value of x, and cut what is left of v in this width
	exact := func(x T) *big.Int {
		if signed {
			return big.NewInt(int64(x))
		}
		return new(big.Int).SetUint64(uint64(x))
	}
	cut := func(v *big.Int) *big.Int {
		r := new(big.Int).Mod(v, span)
		if r.Cmp(high) > 0 {
			r.Sub(r, span)
		}
		return r
	}
	fits := func(v *big.Int) bool { return v.Cmp(low) >= 0 && v.Cmp(high) <= 0 }
	r := rand.New(rand.NewPCG(uint64(width), 9))
	edges := []uint64{0, 1, 2, 3, 7, 8, 1 << (width - 1), 1<<(width-1) - 1, 1<<(width-1) + 1, math.MaxUint64, math.MaxUint64 - 1}
	pick := func() T {
		if r.IntN(2) == 0 {
			return T(edges[r.IntN(len(edges))])
		}
		return T(r.Uint64() >> r.IntN(64))
	}
	same := func(what string, x, y T, got T, want *big.Int) {
		if exact(got).Cmp(want) != 0 {
			t.Fatalf("%s %s(%v, %v) = %v, want %v", name, what, exact(x), exact(y), exact(got), want)
		}
	}
	for range 40_000 {
		x, y := pick(), pick()
		a, b := exact(x), exact(y)
		for _, op := range []struct {
			name    string
			want    *big.Int
			stops   func(T) T
			checked func(T) Option[T]
			wraps   func(T) T
		}{
			{"add", new(big.Int).Add(a, b), x.Add, x.AddChecked, x.AddWrapping},
			{"sub", new(big.Int).Sub(a, b), x.Sub, x.SubChecked, x.SubWrapping},
			{"mul", new(big.Int).Mul(a, b), x.Mul, x.MulChecked, x.MulWrapping},
		} {
			var got T
			stopped := trapped(func() { got = op.stops(y) })
			if stopped == fits(op.want) {
				t.Fatalf("%s %s(%v, %v): stopped %v, want %v", name, op.name, a, b, stopped, op.want)
			}
			if !stopped {
				same(op.name, x, y, got, op.want)
			}
			if c := op.checked(y); c.Some != fits(op.want) || c.Some && exact(c.Value).Cmp(op.want) != 0 {
				t.Fatalf("%s %sChecked(%v, %v) = %v", name, op.name, a, b, c)
			}
			same(op.name+"Wrapping", x, y, op.wraps(y), cut(op.want))
		}
		if b.Sign() != 0 {
			quotient, rest := new(big.Int).QuoRem(a, b, new(big.Int))
			var got T
			stopped := trapped(func() { got = x.Div(y) })
			if stopped == fits(quotient) {
				t.Fatalf("%s div(%v, %v): stopped %v, want %v", name, a, b, stopped, quotient)
			}
			if !stopped {
				same("div", x, y, got, quotient)
			}
			same("rem", x, y, x.Rem(y), rest)
		}
		same("and", x, y, x.And(y), cut(new(big.Int).And(a, b)))
		same("or", x, y, x.Or(y), cut(new(big.Int).Or(a, b)))
		same("xor", x, y, x.Xor(y), cut(new(big.Int).Xor(a, b)))
		same("not", x, x, x.Not(), cut(new(big.Int).Not(a)))
		same("min", x, y, x.Min(y), [2]*big.Int{a, b}[max(0, a.Cmp(b))])
		same("max", x, y, x.Max(y), [2]*big.Int{a, b}[max(0, b.Cmp(a))])
		magnitude := new(big.Int).Abs(a)
		var abs T
		if stopped := trapped(func() { abs = x.Abs() }); stopped == fits(magnitude) {
			t.Fatalf("%s abs(%v): stopped %v", name, a, stopped)
		} else if !stopped {
			same("abs", x, x, abs, magnitude)
		}
		n := Int(r.IntN(140))
		same("shiftLeft", x, T(n), x.ShiftLeft(n), cut(new(big.Int).Lsh(a, uint(n))))
		same("shiftRight", x, T(n), x.ShiftRight(n), new(big.Int).Rsh(a, uint(n))) // floors, as an arithmetic shift does
		pattern := new(big.Int).Mod(a, span)
		turned := func(by int) *big.Int {
			k := uint(((by % int(width)) + int(width)) % int(width))
			return cut(new(big.Int).Or(new(big.Int).Lsh(pattern, k), new(big.Int).Rsh(pattern, width-k)))
		}
		turn := Int(r.IntN(300) - 150)
		same("rotateLeft", x, T(turn), x.RotateLeft(turn), turned(int(turn)))
		same("rotateRight", x, T(turn), x.RotateRight(turn), turned(-int(turn)))
		ones := 0
		for i := range int(width) {
			ones += int(pattern.Bit(i))
		}
		if x.OnesCount() != Int(ones) {
			t.Fatalf("%s onesCount(%v) = %v, want %d", name, a, x.OnesCount(), ones)
		}
		c := a.Cmp(b)
		if x.Eq(y) != (c == 0) || x.Lt(y) != (c < 0) || x.Le(y) != (c <= 0) || x.Gt(y) != (c > 0) || x.Ge(y) != (c >= 0) {
			t.Fatalf("%s compare(%v, %v)", name, a, b)
		}
		if x.NonZero().Some != (a.Sign() != 0) || x.Natural().Some != (a.Sign() >= 0) || x.Positive().Some != (a.Sign() > 0) {
			t.Fatalf("%s proofs of %v", name, a)
		}
		if x.Show() != a.String() {
			t.Fatalf("%s show(%v) = %s", name, a, x.Show())
		}
		// a conversion keeps the low bits of the pattern, read as the other type reads them
		low64 := new(big.Int).And(a, new(big.Int).SetUint64(math.MaxUint64)).Uint64()
		if x.ToByte() != U8(low64) || x.ToU16() != U16(low64) || x.ToU32() != U32(low64) || x.ToU64() != U64(low64) ||
			x.ToI8() != I8(low64) || x.ToI16() != I16(low64) || x.ToI32() != I32(low64) || x.ToInt() != Int(low64) {
			t.Fatalf("%s conversions of %v", name, a)
		}
	}
}

// TestEverySize holds each integer type to exact arithmetic.
func TestEverySize(t *testing.T) {
	everySize[I8](t, "I8", 8, true)
	everySize[I16](t, "I16", 16, true)
	everySize[I32](t, "I32", 32, true)
	everySize[Int](t, "Int", 64, true)
	everySize[U8](t, "U8", 8, false)
	everySize[U16](t, "U16", 16, false)
	everySize[U32](t, "U32", 32, false)
	everySize[U64](t, "U64", 64, false)
}
