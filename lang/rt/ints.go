// One checked integer type per size, each the same but for its width; `sizes_test.go` holds
// them all to exact arithmetic.
package rt

import (
	"math"
	"math/bits"
	"strconv"
)

// Int is 64-bit signed, the default; its operators stop on overflow instead of wrapping.
type Int int64

// addOk adds and says whether the result fits; the base of the three kinds of addition.
func (a Int) addOk(b Int) (Int, bool) {
	s := a + b
	return s, (a^s)&(b^s) >= 0
}

// Add is `a + b`: an overflow stops the program rather than wrapping.
// The overflow check is written inline (instead of calling addOk) so Go's inliner
// pays one call frame instead of two in tight arithmetic loops.
func (a Int) Add(b Int) Int {
	s := a + b
	if (a^s)&(b^s) < 0 {
		panic(overflowInAdd)
	}
	return s
}

// AddChecked gives none on overflow, for code that handles it.
func (a Int) AddChecked(b Int) Option[Int] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[Int]()
}

// subOk subtracts and says whether the result fits.
func (a Int) subOk(b Int) (Int, bool) {
	d := a - b
	return d, (a^b)&(a^d) >= 0
}

// Sub is `a - b`, stopping on overflow.
func (a Int) Sub(b Int) Int {
	d := a - b
	if (a^b)&(a^d) < 0 {
		panic(overflowInSub)
	}
	return d
}

// SubChecked gives none on overflow.
func (a Int) SubChecked(b Int) Option[Int] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[Int]()
}

// mulOk multiplies to 128 bits to see whether the result fits.
func (a Int) mulOk(b Int) (Int, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	// the high word of the signed product
	hi -= uint64(a>>63)&uint64(b) + uint64(b>>63)&uint64(a)
	return Int(lo), int64(hi) == int64(lo)>>63
}

// Mul is `a * b`, stopping on overflow.
func (a Int) Mul(b Int) Int {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}

// MulChecked gives none on overflow.
func (a Int) MulChecked(b Int) Option[Int] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[Int]()
}

// AddWrapping wraps around, for hashes and random numbers where that is meant.
func (a Int) AddWrapping(b Int) Int { return a + b }

// Div is `a / b`, stopping on zero or an unrepresentable result.
func (a Int) Div(b Int) Int {
	if a == math.MinInt64 && b == -1 {
		panic(overflowInDiv)
	}
	return a / b
}

// Rem is `a % b`.
func (a Int) Rem(b Int) Int { return a % b }

// Eq is `===` on integers.
func (a Int) Eq(b Int) bool { return a == b }

// Lt is `<`.
func (a Int) Lt(b Int) bool { return a < b }

// Le is `<=`.
func (a Int) Le(b Int) bool { return a <= b }

// Gt is `>`.
func (a Int) Gt(b Int) bool { return a > b }

// Ge is `>=`.
func (a Int) Ge(b Int) bool { return a >= b }

// NonZero proves a divisor once, so later divisions need no test.
func (a Int) NonZero() Option[Int] {
	if a == 0 {
		return None[Int]()
	}
	return Some(a)
}

// Natural parses "zero or more" into the type.
func (a Int) Natural() Option[Int] {
	if a < 0 {
		return None[Int]()
	}
	return Some(a)
}

// Positive parses "more than zero" into the type.
func (a Int) Positive() Option[Int] {
	if a == 0 {
		return None[Int]()
	}
	return a.Natural()
}

// Widen converts to `Int`, which always holds it.
func (a Int) Widen() Int { return Int(a) }

// ToFloat converts for fractional arithmetic.
func (a Int) ToFloat() float64 { return float64(a) }

// Show writes the number in decimal, as templates and `show` do.
func (a Int) Show() string { return strconv.FormatInt(int64(a), 10) }

// I8 is 8-bit signed; its operators stop on overflow, like every width below and above.
type I8 int8

func (a I8) addOk(b I8) (I8, bool) {
	s := a + b
	return s, (a^s)&(b^s) >= 0
}
func (a I8) Add(b I8) I8 {
	v, ok := a.addOk(b)
	if !ok {
		panic(overflowInAdd)
	}
	return v
}
func (a I8) AddChecked(b I8) Option[I8] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[I8]()
}
func (a I8) subOk(b I8) (I8, bool) {
	d := a - b
	return d, (a^b)&(a^d) >= 0
}
func (a I8) Sub(b I8) I8 {
	v, ok := a.subOk(b)
	if !ok {
		panic(overflowInSub)
	}
	return v
}
func (a I8) SubChecked(b I8) Option[I8] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[I8]()
}
func (a I8) mulOk(b I8) (I8, bool) {
	p := int64(a) * int64(b)
	return I8(p), int64(I8(p)) == p
}
func (a I8) Mul(b I8) I8 {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}
func (a I8) MulChecked(b I8) Option[I8] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[I8]()
}
func (a I8) AddWrapping(b I8) I8 { return a + b }
func (a I8) Div(b I8) I8 {
	if a == math.MinInt8 && b == -1 {
		Trap("integer overflow in div")
	}
	return a / b
}
func (a I8) Rem(b I8) I8  { return a % b }
func (a I8) Eq(b I8) bool { return a == b }
func (a I8) Lt(b I8) bool { return a < b }
func (a I8) Le(b I8) bool { return a <= b }
func (a I8) Gt(b I8) bool { return a > b }
func (a I8) Ge(b I8) bool { return a >= b }
func (a I8) NonZero() Option[I8] {
	if a == 0 {
		return None[I8]()
	}
	return Some(a)
}
func (a I8) Natural() Option[I8] {
	if a < 0 {
		return None[I8]()
	}
	return Some(a)
}
func (a I8) Positive() Option[I8] {
	if a == 0 {
		return None[I8]()
	}
	return a.Natural()
}

func (a I8) Widen() Int       { return Int(a) }
func (a I8) ToFloat() float64 { return float64(a) }
func (a I8) Show() string     { return strconv.FormatInt(int64(a), 10) }

// I16 is 16-bit signed; its operators stop on overflow, like every width below and above.
type I16 int16

func (a I16) addOk(b I16) (I16, bool) {
	s := a + b
	return s, (a^s)&(b^s) >= 0
}
func (a I16) Add(b I16) I16 {
	v, ok := a.addOk(b)
	if !ok {
		panic(overflowInAdd)
	}
	return v
}
func (a I16) AddChecked(b I16) Option[I16] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[I16]()
}
func (a I16) subOk(b I16) (I16, bool) {
	d := a - b
	return d, (a^b)&(a^d) >= 0
}
func (a I16) Sub(b I16) I16 {
	v, ok := a.subOk(b)
	if !ok {
		panic(overflowInSub)
	}
	return v
}
func (a I16) SubChecked(b I16) Option[I16] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[I16]()
}
func (a I16) mulOk(b I16) (I16, bool) {
	p := int64(a) * int64(b)
	return I16(p), int64(I16(p)) == p
}
func (a I16) Mul(b I16) I16 {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}
func (a I16) MulChecked(b I16) Option[I16] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[I16]()
}
func (a I16) AddWrapping(b I16) I16 { return a + b }
func (a I16) Div(b I16) I16 {
	if a == math.MinInt16 && b == -1 {
		Trap("integer overflow in div")
	}
	return a / b
}
func (a I16) Rem(b I16) I16 { return a % b }
func (a I16) Eq(b I16) bool { return a == b }
func (a I16) Lt(b I16) bool { return a < b }
func (a I16) Le(b I16) bool { return a <= b }
func (a I16) Gt(b I16) bool { return a > b }
func (a I16) Ge(b I16) bool { return a >= b }
func (a I16) NonZero() Option[I16] {
	if a == 0 {
		return None[I16]()
	}
	return Some(a)
}
func (a I16) Natural() Option[I16] {
	if a < 0 {
		return None[I16]()
	}
	return Some(a)
}
func (a I16) Positive() Option[I16] {
	if a == 0 {
		return None[I16]()
	}
	return a.Natural()
}

func (a I16) Widen() Int       { return Int(a) }
func (a I16) ToFloat() float64 { return float64(a) }
func (a I16) Show() string     { return strconv.FormatInt(int64(a), 10) }

// I32 is 32-bit signed; its operators stop on overflow, like every width below and above.
type I32 int32

func (a I32) addOk(b I32) (I32, bool) {
	s := a + b
	return s, (a^s)&(b^s) >= 0
}
func (a I32) Add(b I32) I32 {
	v, ok := a.addOk(b)
	if !ok {
		panic(overflowInAdd)
	}
	return v
}
func (a I32) AddChecked(b I32) Option[I32] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[I32]()
}
func (a I32) subOk(b I32) (I32, bool) {
	d := a - b
	return d, (a^b)&(a^d) >= 0
}
func (a I32) Sub(b I32) I32 {
	v, ok := a.subOk(b)
	if !ok {
		panic(overflowInSub)
	}
	return v
}
func (a I32) SubChecked(b I32) Option[I32] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[I32]()
}
func (a I32) mulOk(b I32) (I32, bool) {
	p := int64(a) * int64(b)
	return I32(p), int64(I32(p)) == p
}
func (a I32) Mul(b I32) I32 {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}
func (a I32) MulChecked(b I32) Option[I32] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[I32]()
}
func (a I32) AddWrapping(b I32) I32 { return a + b }
func (a I32) Div(b I32) I32 {
	if a == math.MinInt32 && b == -1 {
		Trap("integer overflow in div")
	}
	return a / b
}
func (a I32) Rem(b I32) I32 { return a % b }
func (a I32) Eq(b I32) bool { return a == b }
func (a I32) Lt(b I32) bool { return a < b }
func (a I32) Le(b I32) bool { return a <= b }
func (a I32) Gt(b I32) bool { return a > b }
func (a I32) Ge(b I32) bool { return a >= b }
func (a I32) NonZero() Option[I32] {
	if a == 0 {
		return None[I32]()
	}
	return Some(a)
}
func (a I32) Natural() Option[I32] {
	if a < 0 {
		return None[I32]()
	}
	return Some(a)
}
func (a I32) Positive() Option[I32] {
	if a == 0 {
		return None[I32]()
	}
	return a.Natural()
}

func (a I32) Widen() Int       { return Int(a) }
func (a I32) ToFloat() float64 { return float64(a) }
func (a I32) Show() string     { return strconv.FormatInt(int64(a), 10) }

// U8 is 8-bit unsigned (a byte); its operators stop on overflow, like every width below and above.
type U8 uint8

func (a U8) addOk(b U8) (U8, bool) {
	s := a + b
	return s, s >= a
}
func (a U8) Add(b U8) U8 {
	v, ok := a.addOk(b)
	if !ok {
		panic(overflowInAdd)
	}
	return v
}
func (a U8) AddChecked(b U8) Option[U8] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[U8]()
}
func (a U8) subOk(b U8) (U8, bool) {
	d := a - b
	return d, b <= a
}
func (a U8) Sub(b U8) U8 {
	v, ok := a.subOk(b)
	if !ok {
		panic(overflowInSub)
	}
	return v
}
func (a U8) SubChecked(b U8) Option[U8] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[U8]()
}
func (a U8) mulOk(b U8) (U8, bool) {
	p := uint64(a) * uint64(b)
	return U8(p), uint64(U8(p)) == p
}
func (a U8) Mul(b U8) U8 {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}
func (a U8) MulChecked(b U8) Option[U8] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[U8]()
}
func (a U8) AddWrapping(b U8) U8 { return a + b }
func (a U8) Div(b U8) U8 {
	return a / b
}
func (a U8) Rem(b U8) U8  { return a % b }
func (a U8) Eq(b U8) bool { return a == b }
func (a U8) Lt(b U8) bool { return a < b }
func (a U8) Le(b U8) bool { return a <= b }
func (a U8) Gt(b U8) bool { return a > b }
func (a U8) Ge(b U8) bool { return a >= b }
func (a U8) NonZero() Option[U8] {
	if a == 0 {
		return None[U8]()
	}
	return Some(a)
}
func (a U8) Natural() Option[U8] { return Some(a) }
func (a U8) Positive() Option[U8] {
	if a == 0 {
		return None[U8]()
	}
	return a.Natural()
}

func (a U8) Widen() Int       { return Int(a) }
func (a U8) ToFloat() float64 { return float64(a) }
func (a U8) Show() string     { return strconv.FormatUint(uint64(a), 10) }

// U16 is 16-bit unsigned; its operators stop on overflow, like every width below and above.
type U16 uint16

func (a U16) addOk(b U16) (U16, bool) {
	s := a + b
	return s, s >= a
}
func (a U16) Add(b U16) U16 {
	v, ok := a.addOk(b)
	if !ok {
		panic(overflowInAdd)
	}
	return v
}
func (a U16) AddChecked(b U16) Option[U16] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[U16]()
}
func (a U16) subOk(b U16) (U16, bool) {
	d := a - b
	return d, b <= a
}
func (a U16) Sub(b U16) U16 {
	v, ok := a.subOk(b)
	if !ok {
		panic(overflowInSub)
	}
	return v
}
func (a U16) SubChecked(b U16) Option[U16] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[U16]()
}
func (a U16) mulOk(b U16) (U16, bool) {
	p := uint64(a) * uint64(b)
	return U16(p), uint64(U16(p)) == p
}
func (a U16) Mul(b U16) U16 {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}
func (a U16) MulChecked(b U16) Option[U16] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[U16]()
}
func (a U16) AddWrapping(b U16) U16 { return a + b }
func (a U16) Div(b U16) U16 {
	return a / b
}
func (a U16) Rem(b U16) U16 { return a % b }
func (a U16) Eq(b U16) bool { return a == b }
func (a U16) Lt(b U16) bool { return a < b }
func (a U16) Le(b U16) bool { return a <= b }
func (a U16) Gt(b U16) bool { return a > b }
func (a U16) Ge(b U16) bool { return a >= b }
func (a U16) NonZero() Option[U16] {
	if a == 0 {
		return None[U16]()
	}
	return Some(a)
}
func (a U16) Natural() Option[U16] { return Some(a) }
func (a U16) Positive() Option[U16] {
	if a == 0 {
		return None[U16]()
	}
	return a.Natural()
}

func (a U16) Widen() Int       { return Int(a) }
func (a U16) ToFloat() float64 { return float64(a) }
func (a U16) Show() string     { return strconv.FormatUint(uint64(a), 10) }

// U32 is 32-bit unsigned; its operators stop on overflow, like every width below and above.
type U32 uint32

func (a U32) addOk(b U32) (U32, bool) {
	s := a + b
	return s, s >= a
}
func (a U32) Add(b U32) U32 {
	v, ok := a.addOk(b)
	if !ok {
		panic(overflowInAdd)
	}
	return v
}
func (a U32) AddChecked(b U32) Option[U32] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[U32]()
}
func (a U32) subOk(b U32) (U32, bool) {
	d := a - b
	return d, b <= a
}
func (a U32) Sub(b U32) U32 {
	v, ok := a.subOk(b)
	if !ok {
		panic(overflowInSub)
	}
	return v
}
func (a U32) SubChecked(b U32) Option[U32] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[U32]()
}
func (a U32) mulOk(b U32) (U32, bool) {
	p := uint64(a) * uint64(b)
	return U32(p), uint64(U32(p)) == p
}
func (a U32) Mul(b U32) U32 {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}
func (a U32) MulChecked(b U32) Option[U32] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[U32]()
}
func (a U32) AddWrapping(b U32) U32 { return a + b }
func (a U32) Div(b U32) U32 {
	return a / b
}
func (a U32) Rem(b U32) U32 { return a % b }
func (a U32) Eq(b U32) bool { return a == b }
func (a U32) Lt(b U32) bool { return a < b }
func (a U32) Le(b U32) bool { return a <= b }
func (a U32) Gt(b U32) bool { return a > b }
func (a U32) Ge(b U32) bool { return a >= b }
func (a U32) NonZero() Option[U32] {
	if a == 0 {
		return None[U32]()
	}
	return Some(a)
}
func (a U32) Natural() Option[U32] { return Some(a) }
func (a U32) Positive() Option[U32] {
	if a == 0 {
		return None[U32]()
	}
	return a.Natural()
}

func (a U32) Widen() Int       { return Int(a) }
func (a U32) ToFloat() float64 { return float64(a) }
func (a U32) Show() string     { return strconv.FormatUint(uint64(a), 10) }

// U64 is 64-bit unsigned; its operators stop on overflow, like every width below and above.
type U64 uint64

func (a U64) addOk(b U64) (U64, bool) {
	s := a + b
	return s, s >= a
}
func (a U64) Add(b U64) U64 {
	v, ok := a.addOk(b)
	if !ok {
		panic(overflowInAdd)
	}
	return v
}
func (a U64) AddChecked(b U64) Option[U64] {
	if v, ok := a.addOk(b); ok {
		return Some(v)
	}
	return None[U64]()
}
func (a U64) subOk(b U64) (U64, bool) {
	d := a - b
	return d, b <= a
}
func (a U64) Sub(b U64) U64 {
	v, ok := a.subOk(b)
	if !ok {
		panic(overflowInSub)
	}
	return v
}
func (a U64) SubChecked(b U64) Option[U64] {
	if v, ok := a.subOk(b); ok {
		return Some(v)
	}
	return None[U64]()
}
func (a U64) mulOk(b U64) (U64, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	return U64(lo), hi == 0
}
func (a U64) Mul(b U64) U64 {
	v, ok := a.mulOk(b)
	if !ok {
		panic(overflowInMul)
	}
	return v
}
func (a U64) MulChecked(b U64) Option[U64] {
	if v, ok := a.mulOk(b); ok {
		return Some(v)
	}
	return None[U64]()
}
func (a U64) AddWrapping(b U64) U64 { return a + b }
func (a U64) Div(b U64) U64 {
	return a / b
}
func (a U64) Rem(b U64) U64 { return a % b }
func (a U64) Eq(b U64) bool { return a == b }
func (a U64) Lt(b U64) bool { return a < b }
func (a U64) Le(b U64) bool { return a <= b }
func (a U64) Gt(b U64) bool { return a > b }
func (a U64) Ge(b U64) bool { return a >= b }
func (a U64) NonZero() Option[U64] {
	if a == 0 {
		return None[U64]()
	}
	return Some(a)
}
func (a U64) Natural() Option[U64] { return Some(a) }
func (a U64) Positive() Option[U64] {
	if a == 0 {
		return None[U64]()
	}
	return a.Natural()
}

func (a U64) Widen() Int       { return Int(a) }
func (a U64) ToFloat() float64 { return float64(a) }
func (a U64) Show() string     { return strconv.FormatUint(uint64(a), 10) }

// Boxed once: a panic with a ready value costs nothing toward the limit on inlining, where a
// call that builds the message would.
var (
	overflowInAdd any = "trap: integer overflow in add"
	overflowInSub any = "trap: integer overflow in sub"
	overflowInMul any = "trap: integer overflow in mul"
	overflowInDiv any = "trap: integer overflow in div"
)
