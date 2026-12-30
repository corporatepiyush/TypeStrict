// Code for every pair of sizes: converting only where the value survives.
package rt

// narrowed is a in the other size, if that size holds it: it must come back the same, and on
// the same side of zero.
func narrowed[To, From integer](a From) Option[To] {
	b := To(a)
	if From(b) != a || (a < 0) != (b < 0) {
		return None[To]()
	}
	return Some(b)
}

// integer is any of the underlying Go integer types.
type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// I8 to other sizes: none when the value would not survive the conversion.
func (a I8) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a I8) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a I8) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a I8) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a I8) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a I8) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a I8) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a I8) ToIntChecked() Option[Int] { return narrowed[Int](a) }

// I16 to other sizes: none when the value would not survive the conversion.
func (a I16) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a I16) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a I16) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a I16) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a I16) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a I16) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a I16) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a I16) ToIntChecked() Option[Int] { return narrowed[Int](a) }

// I32 to other sizes: none when the value would not survive the conversion.
func (a I32) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a I32) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a I32) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a I32) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a I32) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a I32) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a I32) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a I32) ToIntChecked() Option[Int] { return narrowed[Int](a) }

// Int to other sizes: none when the value would not survive the conversion.
func (a Int) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a Int) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a Int) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a Int) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a Int) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a Int) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a Int) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a Int) ToIntChecked() Option[Int] { return narrowed[Int](a) }

// U8 to other sizes: none when the value would not survive the conversion.
func (a U8) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a U8) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a U8) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a U8) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a U8) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a U8) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a U8) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a U8) ToIntChecked() Option[Int] { return narrowed[Int](a) }

// U16 to other sizes: none when the value would not survive the conversion.
func (a U16) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a U16) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a U16) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a U16) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a U16) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a U16) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a U16) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a U16) ToIntChecked() Option[Int] { return narrowed[Int](a) }

// U32 to other sizes: none when the value would not survive the conversion.
func (a U32) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a U32) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a U32) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a U32) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a U32) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a U32) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a U32) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a U32) ToIntChecked() Option[Int] { return narrowed[Int](a) }

// U64 to other sizes: none when the value would not survive the conversion.
func (a U64) ToByteChecked() Option[U8] { return narrowed[U8](a) }
func (a U64) ToU16Checked() Option[U16] { return narrowed[U16](a) }
func (a U64) ToU32Checked() Option[U32] { return narrowed[U32](a) }
func (a U64) ToU64Checked() Option[U64] { return narrowed[U64](a) }
func (a U64) ToI8Checked() Option[I8]   { return narrowed[I8](a) }
func (a U64) ToI16Checked() Option[I16] { return narrowed[I16](a) }
func (a U64) ToI32Checked() Option[I32] { return narrowed[I32](a) }
func (a U64) ToIntChecked() Option[Int] { return narrowed[Int](a) }
