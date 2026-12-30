// What only the compiler's checker is given: its integers, and forms it reads its own way.
// Plain `tsc` is given editor/*.d.ts instead of this file.
// Integers are sized, checked, and not `number`: `+ - * /` and `<` do not apply to them,
// and two sizes never mix. `number` remains the IEEE float.
declare const sizeBrand: unique symbol;
declare const nonZeroBrand: unique symbol;
declare const naturalBrand: unique symbol;

type Size = "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32" | "u64";

// `To` where no value of size `S` is lost, and `Option<To>` otherwise.
type Converted<S, Fitting, To> = S extends Fitting ? To : Option<To>;

interface Integer<S extends Size> extends Inert {
  readonly [sizeBrand]: (size: S) => S;
  // `+ - * / % < <= > >= === !==` are read by the compiler as these
  __add(other: Integer<S>): Integer<S>; // traps on overflow
  __sub(other: Integer<S>): Integer<S>;
  __mul(other: Integer<S>): Integer<S>;
  addChecked(other: Integer<S>): Option<Integer<S>>; // overflow as a value
  subChecked(other: Integer<S>): Option<Integer<S>>;
  mulChecked(other: Integer<S>): Option<Integer<S>>;
  addWrapping(other: Integer<S>): Integer<S>; // wrapping only when asked for
  subWrapping(other: Integer<S>): Integer<S>;
  mulWrapping(other: Integer<S>): Integer<S>;
  // bits; a signed `shiftRight` keeps the sign, and a shift by the width or more clears
  and(other: Integer<S>): Integer<S>;
  or(other: Integer<S>): Integer<S>;
  xor(other: Integer<S>): Integer<S>;
  not(): Integer<S>;
  shiftLeft(count: Int): Integer<S>;
  shiftRight(count: Int): Integer<S>;
  rotateLeft(count: Int): Integer<S>;
  rotateRight(count: Int): Integer<S>;
  onesCount(): Int;
  // To another size. Where every value of this size fits the other, the result is of that size;
  // where one might not, it is an `Option`. Keeping only the low bits is asked for by name.
  toByte(): Converted<S, "u8", Byte>;
  toU16(): Converted<S, "u8" | "u16", Integer<"u16">>;
  toU32(): Converted<S, "u8" | "u16" | "u32", Integer<"u32">>;
  toU64(): Converted<S, "u8" | "u16" | "u32" | "u64", Integer<"u64">>;
  toI8(): Converted<S, "i8", Integer<"i8">>;
  toI16(): Converted<S, "i8" | "i16" | "u8", Integer<"i16">>;
  toI32(): Converted<S, "i8" | "i16" | "i32" | "u8" | "u16", Int32>;
  toInt(): Converted<S, "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32", Int>;
  toByteWrapping(): Byte;
  toU16Wrapping(): Integer<"u16">;
  toU32Wrapping(): Integer<"u32">;
  toU64Wrapping(): Integer<"u64">;
  toI8Wrapping(): Integer<"i8">;
  toI16Wrapping(): Integer<"i16">;
  toI32Wrapping(): Int32;
  toIntWrapping(): Int;
  __div(divisor: NonZero<S>): Integer<S>; // no division by a plain integer
  __rem(divisor: NonZero<S>): Integer<S>;
  __eq(other: Integer<S>): boolean;
  __lt(other: Integer<S>): boolean;
  __le(other: Integer<S>): boolean;
  __gt(other: Integer<S>): boolean;
  __ge(other: Integer<S>): boolean;
  nonZero(): Option<NonZero<S>>;
  natural(): Option<Natural<S>>;
  positive(): Option<Integer<S> & NonZero<S> & Natural<S>>; // at least one: a `Positive`
  widen(): Converted<S, "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32", Int>; // the same as `toInt`
  toFloat(): number;
  readonly [showableBrand]: true;
  show(): string;
}
type NonZero<S extends Size = "i64"> = Integer<S> & { readonly [nonZeroBrand]: true };
type Natural<S extends Size = "i64"> = Integer<S> & { readonly [naturalBrand]: true };

// of integers of every size
interface Integer<S extends Size> {
  min(other: Integer<S>): Integer<S>;
  max(other: Integer<S>): Integer<S>;
  abs(): Integer<S>; // traps for the least signed number, which has none
}
type Int = Integer<"i64">;
type Int32 = Integer<"i32">;
type Byte = Integer<"u8">;

// A whole number is written plainly, and is an integer of the size its place asks for: `Int`
// where nothing asks. The compiler reads `3` to the checker as `__n(3)`. [transpiler] it fits
// its size, is not zero where `NonZero` is asked for, and is not negative where `Natural` is.
declare function __n<C = Int>(value: number): C;
declare function __i(value: number): Int; // a number that is what a `match` arm gives
// A sum of whole numbers, `24 * 60`, is likewise what its place asks: floating-point only
// where a `number` is asked for.
declare function __c<C = Int>(value: number | NoInfer<C>): C;

declare function regex(pattern: string): Unresolved; // not read: the pattern is not a literal
// the compiler reads rules itself; `tsc` is given the reading in editor/regex.d.ts
declare function skip(pattern: string): SkipRule;
declare function lexer<const R extends LexRules>(rules: R): Lexer<KindsOf<R>>;

// a range, marked so that no unchecked integer is one
interface InRange<Lo extends number, Hi extends number> {
  readonly [rangeBrand]: (low: Lo, high: Hi) => [Lo, Hi];
  // the sum of two ranges is a range: the bounds are added by the checker, digit by digit
  plus<C extends number, D extends number>(
    other: Between<C, D> & RangeNatural0<Lo> & RangeNatural0<C>,
  ): Between<RangeSum<Lo, C>, RangeSum<Hi, D>>;
  // the same number seen as a member of a wider range, which the checker compares
  within<L extends number, H extends number>(
    this: Between<Lo, Hi> & RangeCovers<Lo, Hi, L, H>,
  ): Between<L, H>;
}
type Between<Lo extends number, Hi extends number> = Int & InRange<Lo, Hi> & RangeProofs<Lo, Hi>;

// the compiler says what a cell started with a bare literal holds, before the checker sees it
declare function ref<T>(initial: T & NoInfer<PlainData<T>>): STM<Ref<T>>;
