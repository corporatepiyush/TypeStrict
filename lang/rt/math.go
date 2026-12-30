// Mathematics on floating point numbers. Each is small enough for Go to inline.
package rt

import (
	"math"
	"strconv"
)

// Floating-point functions, passed through to Go's library.
func Sqrt(x float64) float64     { return math.Sqrt(x) }
func Abs(x float64) float64      { return math.Abs(x) }
func Floor(x float64) float64    { return math.Floor(x) }
func Ceil(x float64) float64     { return math.Ceil(x) }
func Round(x float64) float64    { return math.Round(x) }
func Trunc(x float64) float64    { return math.Trunc(x) }
func Sin(x float64) float64      { return math.Sin(x) }
func Cos(x float64) float64      { return math.Cos(x) }
func Tan(x float64) float64      { return math.Tan(x) }
func Asin(x float64) float64     { return math.Asin(x) }
func Acos(x float64) float64     { return math.Acos(x) }
func Atan(x float64) float64     { return math.Atan(x) }
func Exp(x float64) float64      { return math.Exp(x) }
func Log(x float64) float64      { return math.Log(x) }
func Pow(x, y float64) float64   { return math.Pow(x, y) }
func Atan2(x, y float64) float64 { return math.Atan2(x, y) }
func Min(x, y float64) float64   { return math.Min(x, y) }
func Max(x, y float64) float64   { return math.Max(x, y) }

func ToFixed(x float64, digits Int) string {
	return strconv.FormatFloat(x, 'f', int(max(0, min(digits, 100))), 64)
}

// Min, Max and Abs on integers; Abs stops on the one value with no positive form.
func (a Int) Min(b Int) Int { return min(a, b) }
func (a Int) Max(b Int) Int { return max(a, b) }
func (a Int) Abs() Int {
	if a == math.MinInt64 {
		Trap("integer overflow in abs")
	}
	return max(a, -a)
}

// min, max and abs of the other sizes; the least signed number has no absolute value.
func (a I8) Min(b I8) I8 { return min(a, b) }
func (a I8) Max(b I8) I8 { return max(a, b) }
func (a I8) Abs() I8 {
	if a == math.MinInt8 {
		Trap("integer overflow in abs")
	}
	return max(a, -a)
}
func (a I16) Min(b I16) I16 { return min(a, b) }
func (a I16) Max(b I16) I16 { return max(a, b) }
func (a I16) Abs() I16 {
	if a == math.MinInt16 {
		Trap("integer overflow in abs")
	}
	return max(a, -a)
}
func (a I32) Min(b I32) I32 { return min(a, b) }
func (a I32) Max(b I32) I32 { return max(a, b) }
func (a I32) Abs() I32 {
	if a == math.MinInt32 {
		Trap("integer overflow in abs")
	}
	return max(a, -a)
}
func (a U8) Min(b U8) U8    { return min(a, b) }
func (a U8) Max(b U8) U8    { return max(a, b) }
func (a U8) Abs() U8        { return a }
func (a U16) Min(b U16) U16 { return min(a, b) }
func (a U16) Max(b U16) U16 { return max(a, b) }
func (a U16) Abs() U16      { return a }
func (a U32) Min(b U32) U32 { return min(a, b) }
func (a U32) Max(b U32) U32 { return max(a, b) }
func (a U32) Abs() U32      { return a }
func (a U64) Min(b U64) U64 { return min(a, b) }
func (a U64) Max(b U64) U64 { return max(a, b) }
func (a U64) Abs() U64      { return a }
