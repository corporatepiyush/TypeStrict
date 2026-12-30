// Bit operations and conversions between sizes, for each integer type.
package rt

import "math/bits"

// Boxed once so shift() stays tiny and inlines into ShiftLeft/ShiftRight.
var negativeShift any = "trap: a shift by a negative amount"

// shift validates and clamps a shift count: a negative count traps, while a count
// at or past 64 clamps to 64 (clearing unsigned/left shifts and sign-filling signed right shifts).
func shift(n Int) uint {
	if n < 0 {
		panic(negativeShift)
	}
	return uint(min(n, 64))
}

// Int: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a Int) And(b Int) Int         { return a & b }
func (a Int) Or(b Int) Int          { return a | b }
func (a Int) Xor(b Int) Int         { return a ^ b }
func (a Int) Not() Int              { return ^a }
func (a Int) ShiftLeft(n Int) Int   { return a << shift(n) }
func (a Int) ShiftRight(n Int) Int  { return a >> shift(n) }
func (a Int) RotateLeft(n Int) Int  { return Int(bits.RotateLeft64(uint64(a), int(n))) }
func (a Int) RotateRight(n Int) Int { return Int(bits.RotateLeft64(uint64(a), -int(n))) }
func (a Int) SubWrapping(b Int) Int { return a - b }
func (a Int) MulWrapping(b Int) Int { return a * b }
func (a Int) OnesCount() Int        { return Int(bits.OnesCount64(uint64(uint64(a)))) }
func (a Int) ToByte() U8            { return U8(a) }
func (a Int) ToU16() U16            { return U16(a) }
func (a Int) ToU32() U32            { return U32(a) }
func (a Int) ToU64() U64            { return U64(a) }
func (a Int) ToI8() I8              { return I8(a) }
func (a Int) ToI16() I16            { return I16(a) }
func (a Int) ToI32() I32            { return I32(a) }
func (a Int) ToInt() Int            { return Int(a) }

// I8: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a I8) And(b I8) I8          { return a & b }
func (a I8) Or(b I8) I8           { return a | b }
func (a I8) Xor(b I8) I8          { return a ^ b }
func (a I8) Not() I8              { return ^a }
func (a I8) ShiftLeft(n Int) I8   { return a << shift(n) }
func (a I8) ShiftRight(n Int) I8  { return a >> shift(n) }
func (a I8) RotateLeft(n Int) I8  { return I8(bits.RotateLeft8(uint8(a), int(n))) }
func (a I8) RotateRight(n Int) I8 { return I8(bits.RotateLeft8(uint8(a), -int(n))) }
func (a I8) SubWrapping(b I8) I8  { return a - b }
func (a I8) MulWrapping(b I8) I8  { return a * b }
func (a I8) OnesCount() Int       { return Int(bits.OnesCount64(uint64(uint8(a)))) }
func (a I8) ToByte() U8           { return U8(a) }
func (a I8) ToU16() U16           { return U16(a) }
func (a I8) ToU32() U32           { return U32(a) }
func (a I8) ToU64() U64           { return U64(a) }
func (a I8) ToI8() I8             { return I8(a) }
func (a I8) ToI16() I16           { return I16(a) }
func (a I8) ToI32() I32           { return I32(a) }
func (a I8) ToInt() Int           { return Int(a) }

// I16: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a I16) And(b I16) I16         { return a & b }
func (a I16) Or(b I16) I16          { return a | b }
func (a I16) Xor(b I16) I16         { return a ^ b }
func (a I16) Not() I16              { return ^a }
func (a I16) ShiftLeft(n Int) I16   { return a << shift(n) }
func (a I16) ShiftRight(n Int) I16  { return a >> shift(n) }
func (a I16) RotateLeft(n Int) I16  { return I16(bits.RotateLeft16(uint16(a), int(n))) }
func (a I16) RotateRight(n Int) I16 { return I16(bits.RotateLeft16(uint16(a), -int(n))) }
func (a I16) SubWrapping(b I16) I16 { return a - b }
func (a I16) MulWrapping(b I16) I16 { return a * b }
func (a I16) OnesCount() Int        { return Int(bits.OnesCount64(uint64(uint16(a)))) }
func (a I16) ToByte() U8            { return U8(a) }
func (a I16) ToU16() U16            { return U16(a) }
func (a I16) ToU32() U32            { return U32(a) }
func (a I16) ToU64() U64            { return U64(a) }
func (a I16) ToI8() I8              { return I8(a) }
func (a I16) ToI16() I16            { return I16(a) }
func (a I16) ToI32() I32            { return I32(a) }
func (a I16) ToInt() Int            { return Int(a) }

// I32: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a I32) And(b I32) I32         { return a & b }
func (a I32) Or(b I32) I32          { return a | b }
func (a I32) Xor(b I32) I32         { return a ^ b }
func (a I32) Not() I32              { return ^a }
func (a I32) ShiftLeft(n Int) I32   { return a << shift(n) }
func (a I32) ShiftRight(n Int) I32  { return a >> shift(n) }
func (a I32) RotateLeft(n Int) I32  { return I32(bits.RotateLeft32(uint32(a), int(n))) }
func (a I32) RotateRight(n Int) I32 { return I32(bits.RotateLeft32(uint32(a), -int(n))) }
func (a I32) SubWrapping(b I32) I32 { return a - b }
func (a I32) MulWrapping(b I32) I32 { return a * b }
func (a I32) OnesCount() Int        { return Int(bits.OnesCount64(uint64(uint32(a)))) }
func (a I32) ToByte() U8            { return U8(a) }
func (a I32) ToU16() U16            { return U16(a) }
func (a I32) ToU32() U32            { return U32(a) }
func (a I32) ToU64() U64            { return U64(a) }
func (a I32) ToI8() I8              { return I8(a) }
func (a I32) ToI16() I16            { return I16(a) }
func (a I32) ToI32() I32            { return I32(a) }
func (a I32) ToInt() Int            { return Int(a) }

// U8: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a U8) And(b U8) U8          { return a & b }
func (a U8) Or(b U8) U8           { return a | b }
func (a U8) Xor(b U8) U8          { return a ^ b }
func (a U8) Not() U8              { return ^a }
func (a U8) ShiftLeft(n Int) U8   { return a << shift(n) }
func (a U8) ShiftRight(n Int) U8  { return a >> shift(n) }
func (a U8) RotateLeft(n Int) U8  { return U8(bits.RotateLeft8(uint8(a), int(n))) }
func (a U8) RotateRight(n Int) U8 { return U8(bits.RotateLeft8(uint8(a), -int(n))) }
func (a U8) SubWrapping(b U8) U8  { return a - b }
func (a U8) MulWrapping(b U8) U8  { return a * b }
func (a U8) OnesCount() Int       { return Int(bits.OnesCount64(uint64(uint8(a)))) }
func (a U8) ToByte() U8           { return U8(a) }
func (a U8) ToU16() U16           { return U16(a) }
func (a U8) ToU32() U32           { return U32(a) }
func (a U8) ToU64() U64           { return U64(a) }
func (a U8) ToI8() I8             { return I8(a) }
func (a U8) ToI16() I16           { return I16(a) }
func (a U8) ToI32() I32           { return I32(a) }
func (a U8) ToInt() Int           { return Int(a) }

// U16: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a U16) And(b U16) U16         { return a & b }
func (a U16) Or(b U16) U16          { return a | b }
func (a U16) Xor(b U16) U16         { return a ^ b }
func (a U16) Not() U16              { return ^a }
func (a U16) ShiftLeft(n Int) U16   { return a << shift(n) }
func (a U16) ShiftRight(n Int) U16  { return a >> shift(n) }
func (a U16) RotateLeft(n Int) U16  { return U16(bits.RotateLeft16(uint16(a), int(n))) }
func (a U16) RotateRight(n Int) U16 { return U16(bits.RotateLeft16(uint16(a), -int(n))) }
func (a U16) SubWrapping(b U16) U16 { return a - b }
func (a U16) MulWrapping(b U16) U16 { return a * b }
func (a U16) OnesCount() Int        { return Int(bits.OnesCount64(uint64(uint16(a)))) }
func (a U16) ToByte() U8            { return U8(a) }
func (a U16) ToU16() U16            { return U16(a) }
func (a U16) ToU32() U32            { return U32(a) }
func (a U16) ToU64() U64            { return U64(a) }
func (a U16) ToI8() I8              { return I8(a) }
func (a U16) ToI16() I16            { return I16(a) }
func (a U16) ToI32() I32            { return I32(a) }
func (a U16) ToInt() Int            { return Int(a) }

// U32: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a U32) And(b U32) U32         { return a & b }
func (a U32) Or(b U32) U32          { return a | b }
func (a U32) Xor(b U32) U32         { return a ^ b }
func (a U32) Not() U32              { return ^a }
func (a U32) ShiftLeft(n Int) U32   { return a << shift(n) }
func (a U32) ShiftRight(n Int) U32  { return a >> shift(n) }
func (a U32) RotateLeft(n Int) U32  { return U32(bits.RotateLeft32(uint32(a), int(n))) }
func (a U32) RotateRight(n Int) U32 { return U32(bits.RotateLeft32(uint32(a), -int(n))) }
func (a U32) SubWrapping(b U32) U32 { return a - b }
func (a U32) MulWrapping(b U32) U32 { return a * b }
func (a U32) OnesCount() Int        { return Int(bits.OnesCount64(uint64(uint32(a)))) }
func (a U32) ToByte() U8            { return U8(a) }
func (a U32) ToU16() U16            { return U16(a) }
func (a U32) ToU32() U32            { return U32(a) }
func (a U32) ToU64() U64            { return U64(a) }
func (a U32) ToI8() I8              { return I8(a) }
func (a U32) ToI16() I16            { return I16(a) }
func (a U32) ToI32() I32            { return I32(a) }
func (a U32) ToInt() Int            { return Int(a) }

// U64: bit operations, wrapping arithmetic and conversions, used by hashes and binary formats.
func (a U64) And(b U64) U64         { return a & b }
func (a U64) Or(b U64) U64          { return a | b }
func (a U64) Xor(b U64) U64         { return a ^ b }
func (a U64) Not() U64              { return ^a }
func (a U64) ShiftLeft(n Int) U64   { return a << shift(n) }
func (a U64) ShiftRight(n Int) U64  { return a >> shift(n) }
func (a U64) RotateLeft(n Int) U64  { return U64(bits.RotateLeft64(uint64(a), int(n))) }
func (a U64) RotateRight(n Int) U64 { return U64(bits.RotateLeft64(uint64(a), -int(n))) }
func (a U64) SubWrapping(b U64) U64 { return a - b }
func (a U64) MulWrapping(b U64) U64 { return a * b }
func (a U64) OnesCount() Int        { return Int(bits.OnesCount64(uint64(uint64(a)))) }
func (a U64) ToByte() U8            { return U8(a) }
func (a U64) ToU16() U16            { return U16(a) }
func (a U64) ToU32() U32            { return U32(a) }
func (a U64) ToU64() U64            { return U64(a) }
func (a U64) ToI8() I8              { return I8(a) }
func (a U64) ToI16() I16            { return I16(a) }
func (a U64) ToI32() I32            { return I32(a) }
func (a U64) ToInt() Int            { return Int(a) }
