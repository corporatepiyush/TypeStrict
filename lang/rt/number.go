// Writing numbers onto a string being built, without a string for each.
package rt

import "math"

import "strconv"

// AppendInt writes a signed integer, as `show` would, onto a buffer.
func AppendInt[T ~int64 | ~int32 | ~int16 | ~int8](b []byte, v T) []byte {
	return strconv.AppendInt(b, int64(v), 10)
}

// AppendUint writes an unsigned one.
func AppendUint[T ~uint64 | ~uint32 | ~uint16 | ~uint8](b []byte, v T) []byte {
	return strconv.AppendUint(b, uint64(v), 10)
}

// Exact is a number as a value of the running program, so that Go does not work it out as a
// constant: `10.0 * 1e308` is infinity and `-0.0` is negative zero.
func Exact(x float64) float64 { return x }

// Infinity is what a literal too large for a float means.
func Infinity() float64 { return math.Inf(1) }
