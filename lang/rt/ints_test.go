package rt

import (
	"math"
	"math/big"
	"math/rand/v2"
	"testing"
)

// Every checked operation against arbitrary-precision arithmetic, at the edges and at random.
func TestCheckedArithmetic(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	edges := []int64{math.MinInt64, math.MinInt64 + 1, math.MinInt32, -65536, -256, -129, -128, -3, -2, -1, 0, 1, 2, 3, 127, 128, 255, 256, 65535, 65536, math.MaxInt32, math.MaxUint32, 3037000499, 3037000500, math.MaxInt64 - 1, math.MaxInt64}
	pick := func() int64 {
		if r.IntN(2) == 0 {
			return edges[r.IntN(len(edges))]
		}
		return int64(r.Uint64() >> r.IntN(64))
	}
	ops := []struct {
		name string
		big  func(z, x, y *big.Int) *big.Int
	}{{"add", (*big.Int).Add}, {"sub", (*big.Int).Sub}, {"mul", (*big.Int).Mul}}
	for range 200_000 {
		x, y := pick(), pick()
		check := func(kind string, a, b, low, high *big.Int, got [3]func() (uint64, bool)) {
			for i, op := range ops {
				want := op.big(new(big.Int), a, b)
				fits := want.Cmp(low) >= 0 && want.Cmp(high) <= 0
				v, ok := got[i]()
				if ok != fits || ok && v != want.Uint64() && int64(v) != want.Int64() {
					t.Fatalf("%s %s %v %v: got %d %v, want %v", kind, op.name, a, b, v, ok, want)
				}
			}
		}
		signed := func(x int64, bits uint) int64 { return x << (64 - bits) >> (64 - bits) }
		limits := func(bits uint) (*big.Int, *big.Int) {
			top := new(big.Int).Lsh(big.NewInt(1), bits-1)
			return new(big.Int).Neg(top), top.Sub(top, big.NewInt(1))
		}
		a, b := Int(x), Int(y)
		low, high := limits(64)
		check("i64", big.NewInt(x), big.NewInt(y), low, high, [3]func() (uint64, bool){
			func() (uint64, bool) { v, ok := a.addOk(b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := a.subOk(b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := a.mulOk(b); return uint64(v), ok }})
		i32a, i32b := I32(x), I32(y)
		low, high = limits(32)
		check("i32", big.NewInt(signed(x, 32)), big.NewInt(signed(y, 32)), low, high, [3]func() (uint64, bool){
			func() (uint64, bool) { v, ok := i32a.addOk(i32b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := i32a.subOk(i32b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := i32a.mulOk(i32b); return uint64(v), ok }})
		i8a, i8b := I8(x), I8(y)
		low, high = limits(8)
		check("i8", big.NewInt(signed(x, 8)), big.NewInt(signed(y, 8)), low, high, [3]func() (uint64, bool){
			func() (uint64, bool) { v, ok := i8a.addOk(i8b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := i8a.subOk(i8b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := i8a.mulOk(i8b); return uint64(v), ok }})
		zero := new(big.Int)
		top := func(bits uint) *big.Int {
			m := new(big.Int).Lsh(big.NewInt(1), bits)
			return m.Sub(m, big.NewInt(1))
		}
		u, w := U64(x), U64(y)
		check("u64", new(big.Int).SetUint64(uint64(x)), new(big.Int).SetUint64(uint64(y)), zero, top(64), [3]func() (uint64, bool){
			func() (uint64, bool) { v, ok := u.addOk(w); return uint64(v), ok },
			func() (uint64, bool) { v, ok := u.subOk(w); return uint64(v), ok },
			func() (uint64, bool) { v, ok := u.mulOk(w); return uint64(v), ok }})
		u32a, u32b := U32(x), U32(y)
		check("u32", new(big.Int).SetUint64(uint64(uint32(x))), new(big.Int).SetUint64(uint64(uint32(y))), zero, top(32), [3]func() (uint64, bool){
			func() (uint64, bool) { v, ok := u32a.addOk(u32b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := u32a.subOk(u32b); return uint64(v), ok },
			func() (uint64, bool) { v, ok := u32a.mulOk(u32b); return uint64(v), ok }})
	}
}
