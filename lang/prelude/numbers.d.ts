// P4: brand CompileError with `never` so user objects `{ compileError: "..." }` can never forge error guards.
declare const compileErrorBrand: unique symbol;
interface CompileError<M extends string> { readonly [compileErrorBrand]: never; readonly compileError: M }
// A literal type stands for one value. `b ? 0 : 5` has the type `0 | 5`, which a
// conditional type would otherwise check as a whole and wave through.
type LiteralSeveral<T, U = T> = T extends unknown ? ([U] extends [T] ? false : true) : never;
type LiteralOne<T> = [LiteralSeveral<T>] extends [false] ? unknown : CompileError<"one literal is required, not a choice of several">;
type IntegerLiteral<N extends number> =
  number extends N ? CompileError<"write the number itself here, not a variable">
  : [LiteralSeveral<N>] extends [false]
    ? (`${N}` extends `${string}.${string}` | `${string}e${string}` | `${string}E${string}` ? CompileError<"not a whole number"> : N)
  : CompileError<"one literal is required, not a choice of several">;
type NonZeroLiteral<N extends number> = `${N}` extends "0" ? CompileError<"zero is not allowed"> : unknown;
type NaturalLiteral<N extends number> = `${N}` extends `-${string}` ? CompileError<"a natural number cannot be negative"> : unknown;
declare function text(value: number | boolean): string;
// ---- ranges: an integer known to lie between two literals, both included ----
// A range with a positive lower bound is already a `NonZero` and a `Natural`, so it divides
// and sleeps without another check. Outside data is checked by the schema derived from its type.
type RangeLonger<A extends string, B extends string> =
  A extends `${string}${infer AR}` ? (B extends `${string}${infer BR}` ? RangeLonger<AR, BR> : "gt") : B extends "" ? "eq" : "lt";
type RangeDigits<A extends string, B extends string> = // equal lengths
  A extends `${infer AH}${infer AT}` ? (B extends `${infer BH}${infer BT}` ? (AH extends BH ? RangeDigits<AT, BT>
    : "0123456789" extends `${string}${AH}${string}${BH}${string}` ? true : false) : false) : true;
type RangeNatural<A extends string, B extends string> =
  RangeLonger<A, B> extends "lt" ? true : RangeLonger<A, B> extends "gt" ? false : RangeDigits<A, B>;
type RangeLe<A extends string, B extends string> =
  A extends `-${infer X}` ? (B extends `-${infer Y}` ? RangeNatural<Y, X> : true) : B extends `-${string}` ? false : RangeNatural<A, B>;
declare const rangeBrand: unique symbol;
type RangeNatural0<N extends number> =
  number extends N ? CompileError<"the bounds must be literals">
  : `${N}` extends `-${string}` ? CompileError<"adding ranges needs bounds that are not negative"> : unknown;
type RangeCovers<Lo extends number, Hi extends number, L extends number, H extends number> =
  number extends L | H ? CompileError<"write the wider bounds: within<0, 100>()">
  : IntegerLiteral<L> extends CompileError<infer M> ? CompileError<M>
  : IntegerLiteral<H> extends CompileError<infer M> ? CompileError<M>
  : [RangeLe<`${L}`, `${Lo}`>, RangeLe<`${Hi}`, `${H}`>] extends [true, true] ? unknown : CompileError<"the wider range must cover this one">;
type RangeDigit = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9";
type RangeUnits = { "0": []; "1": [0]; "2": [0, 0]; "3": [0, 0, 0]; "4": [0, 0, 0, 0]; "5": [0, 0, 0, 0, 0];
  "6": [0, 0, 0, 0, 0, 0]; "7": [0, 0, 0, 0, 0, 0, 0]; "8": [0, 0, 0, 0, 0, 0, 0, 0]; "9": [0, 0, 0, 0, 0, 0, 0, 0, 0] };
type RangeReverse<S extends string, A extends string = ""> = S extends `${infer H}${infer T}` ? RangeReverse<T, `${H}${A}`> : A;
type RangeColumn<N extends number> = `${N}` extends `1${infer U extends RangeDigit}` ? [1, U] : [0, `${N}`];
type RangeAdd<A extends string, B extends string, C extends 0 | 1 = 0, Out extends string = ""> =
  A extends `${infer AH extends RangeDigit}${infer AT}`
    ? B extends `${infer BH extends RangeDigit}${infer BT}`
      ? RangeColumn<[...RangeUnits[AH], ...RangeUnits[BH], ...(C extends 1 ? [0] : [])]["length"] & number> extends [infer C2 extends 0 | 1, infer D extends string]
        ? RangeAdd<AT, BT, C2, `${D}${Out}`> : never
      : RangeAdd<A, "0", C, Out>
    : B extends "" ? (C extends 1 ? `1${Out}` : Out) : RangeAdd<"0", B, C, Out>;
type RangeSum<A extends number, B extends number> =
  RangeAdd<RangeReverse<`${A}`>, RangeReverse<`${B}`>> extends `${infer N extends number}` ? N : number;
// a range that stays above zero, or below it, has no zero in it
type RangeProofs<Lo extends number, Hi extends number> =
  RangeLe<"1", `${Lo}`> extends true ? NonZero & Natural : RangeLe<"0", `${Lo}`> extends true ? Natural
    : `${Hi}` extends `-${string}` ? NonZero : unknown;
type RangeValid<Lo extends number, Hi extends number> =
  number extends Lo | Hi ? CompileError<"write the bounds: between<1, 10>(n)">
  : IntegerLiteral<Lo> extends CompileError<infer M> ? CompileError<M>
  : IntegerLiteral<Hi> extends CompileError<infer M> ? CompileError<M>
  : RangeLe<`${Lo}`, `${Hi}`> extends true ? unknown : CompileError<"the range is empty">;
declare function between<Lo extends number, Hi extends number>(
  value: Int & RangeValid<NoInfer<Lo>, NoInfer<Hi>>,
): Option<Between<Lo, Hi>>;

// The integers from `from` up to but not including `to`.
declare function range(from: Int, to: Int): List<Int>;

// A float that is known not to be NaN or infinite.
declare const finiteBrand: unique symbol;
type Finite = number & { readonly [finiteBrand]: true };
declare function finite(value: number): Option<Finite>;
