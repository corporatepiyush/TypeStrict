// What plain `tsc`, and so an editor, is told of integers, in place of ../integers.d.ts.
//
// The compiler reads `a + b` and `3` in its own way before the checker sees them. `tsc` alone
// cannot, so here an integer is a `number` with an optional mark: operators and literals type,
// and two sizes still do not mix. An integer mixed with a float is caught by the compiler only.
declare const sizeBrand: unique symbol;
declare const nonZeroBrand: unique symbol;
declare const naturalBrand: unique symbol;

type Size = "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32" | "u64";
type Converted<S, Fitting, To> = S extends Fitting ? To : Option<To>;

type Integer<S extends Size = "i64"> = number & { readonly [sizeBrand]?: S };
type NonZero<S extends Size = "i64"> = Integer<S> & { readonly [nonZeroBrand]?: true };
type Natural<S extends Size = "i64"> = Integer<S> & { readonly [naturalBrand]?: true };
type Int = Integer<"i64">;
type Int32 = Integer<"i32">;
type Byte = Integer<"u8">;

// a bare literal receiver is an integer, not that one number
type Wide<T> = keyof T extends keyof number ? number : T;

// the size of an integer receiver
type SizeOf<T> = T extends { readonly [sizeBrand]?: infer S } ? Extract<S, Size> : "i64";

// The methods of integers, on every number, since to `tsc` alone an integer is one.
interface Number {
  addChecked<T extends number>(this: T, other: NoInfer<Wide<T>>): Option<Wide<T>>;
  subChecked<T extends number>(this: T, other: NoInfer<Wide<T>>): Option<Wide<T>>;
  mulChecked<T extends number>(this: T, other: NoInfer<Wide<T>>): Option<Wide<T>>;
  addWrapping<T extends number>(this: T, other: NoInfer<Wide<T>>): Wide<T>;
  subWrapping<T extends number>(this: T, other: NoInfer<Wide<T>>): Wide<T>;
  mulWrapping<T extends number>(this: T, other: NoInfer<Wide<T>>): Wide<T>;
  and<T extends number>(this: T, other: NoInfer<Wide<T>>): Wide<T>;
  or<T extends number>(this: T, other: NoInfer<Wide<T>>): Wide<T>;
  xor<T extends number>(this: T, other: NoInfer<Wide<T>>): Wide<T>;
  not<T extends number>(this: T): Wide<T>;
  shiftLeft<T extends number>(this: T, count: Int): Wide<T>;
  shiftRight<T extends number>(this: T, count: Int): Wide<T>;
  rotateLeft<T extends number>(this: T, count: Int): Wide<T>;
  rotateRight<T extends number>(this: T, count: Int): Wide<T>;
  onesCount(): Int;
  toByte<T extends number>(this: T): Converted<SizeOf<T>, "u8", Byte>;
  toU16<T extends number>(this: T): Converted<SizeOf<T>, "u8" | "u16", Integer<"u16">>;
  toU32<T extends number>(this: T): Converted<SizeOf<T>, "u8" | "u16" | "u32", Integer<"u32">>;
  toU64<T extends number>(this: T): Converted<SizeOf<T>, "u8" | "u16" | "u32" | "u64", Integer<"u64">>;
  toI8<T extends number>(this: T): Converted<SizeOf<T>, "i8", Integer<"i8">>;
  toI16<T extends number>(this: T): Converted<SizeOf<T>, "i8" | "i16" | "u8", Integer<"i16">>;
  toI32<T extends number>(this: T): Converted<SizeOf<T>, "i8" | "i16" | "i32" | "u8" | "u16", Int32>;
  widen<T extends number>(this: T): Converted<SizeOf<T>, "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32", Int>;
  toByteWrapping(): Byte;
  toU16Wrapping(): Integer<"u16">;
  toU32Wrapping(): Integer<"u32">;
  toU64Wrapping(): Integer<"u64">;
  toI8Wrapping(): Integer<"i8">;
  toI16Wrapping(): Integer<"i16">;
  toI32Wrapping(): Int32;
  toIntWrapping(): Int;
  nonZero<T extends number>(this: T): Option<T & NonZero<SizeOf<T>>>;
  natural<T extends number>(this: T): Option<T & Natural<SizeOf<T>>>;
  positive<T extends number>(this: T): Option<T & NonZero<SizeOf<T>> & Natural<SizeOf<T>>>;
  // of an integer; of a float, the whole part, as math.d.ts says
  toInt<T extends number>(this: T): typeof sizeBrand extends keyof T ? Converted<SizeOf<T>, "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32", Int> : Option<Int>;
  toFloat(): number;
  show(): string;
}

// A range is unmarked to `tsc`, so that a literal is one; the compiler checks the bounds.
type InRange<Lo extends number, Hi extends number> = { readonly [rangeBrand]?: [Lo, Hi] };
type Between<Lo extends number, Hi extends number> = Int & InRange<Lo, Hi>;
type RangeLow<T> = T extends { readonly [rangeBrand]?: readonly [infer L extends number, number] } ? L : never;
type RangeHigh<T> = T extends { readonly [rangeBrand]?: readonly [number, infer H extends number] } ? H : never;
type RangeAdded<T, U> = typeof rangeBrand extends keyof T & keyof U
  ? Between<RangeSum<RangeLow<T>, RangeLow<U>>, RangeSum<RangeHigh<T>, RangeHigh<U>>> : number;
type RangeWider<T, L extends number, H extends number> =
  typeof rangeBrand extends keyof T
    ? RangeCovers<RangeLow<T>, RangeHigh<T>, L, H> extends CompileError<infer M> ? CompileError<M> : Between<L, H>
    : Between<L, H>;
interface Number {
  plus<C extends number>(other: C): RangeAdded<this, C>;
  within<L extends number, H extends number>(): RangeWider<this, L, H>;
}
