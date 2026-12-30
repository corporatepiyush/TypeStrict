// Data from outside is `Untrusted`: it has no fields and no methods. The only way in is a
// Schema, so the run-time check and the compile-time type cannot drift apart.
declare const untrustedBrand: unique symbol;
interface Untrusted extends Inert { readonly [untrustedBrand]: true }

type DecodeError =
  | { readonly tag: "syntax" }
  | { readonly tag: "missing"; readonly field: string }
  | { readonly tag: "unexpected"; readonly field: string }
  | { readonly tag: "duplicate"; readonly field: string }
  | { readonly tag: "wrongType"; readonly field: string }
  | { readonly tag: "invalid"; readonly field: string }
  | { readonly tag: "tooLarge" };

interface Schema<T> extends Inert {
  // The runtime rejects missing, unknown and duplicate fields, and limits size and depth.
  decode(input: Untrusted): Result<T, DecodeError>;
  readonly encode: (value: T) => string;
}
// The schema of a type, written by the compiler from the type itself, so the two cannot
// differ: records, tagged unions, lists, options (a field that may be absent), tuples,
// dictionaries by text, unions of unlike values such as `Int | string`, ranges and marked
// numbers and lists (`NonZero`, `Byte`, `NonEmptyList`), checked newtypes and recursive types.
// [transpiler] generates the decoder.
type Undecodable<T, Seen = never, D extends 0[] = []> = UndecodableEach<T, T, Seen, D>;
type UndecodableEach<T, Whole, Seen, D extends 0[]> = T extends unknown ? UndecodableOne<T, Seen, D, Whole> : never;
// a number written in one case that no other case has under that name: reading it says which
type HoldingToo<Whole, K, V> = Whole extends unknown ? K extends keyof Whole ? V extends Whole[K] ? Whole : never : never : never;
type Telling<T, Whole, K> = [Whole] extends [T] ? false : K extends keyof T
  ? T[K] extends number ? number extends T[K] ? false : [HoldingToo<Whole, K, T[K]>] extends [T] ? true : false : false
  : false;
type UndecodableOne<T, Seen, D extends 0[], Whole> =
  D["length"] extends 24 ? never : // a type that holds itself at ever larger ones ends here
  SameAs<T> extends Seen ? never
  : T extends Refined<infer B, infer _N> ? Undecodable<B, Seen | SameAs<T>, [...D, 0]> // the check is run
  : T extends import("std/secrets").Secret<string> ? never
  : T extends string ? never // literals are listed in the schema and checked
  : T extends Dict<infer K, infer V> ? (string extends K ? Undecodable<V, Seen | SameAs<T>, [...D, 0]> : true)
  : T extends boolean ? never
  : T extends InRange<infer _Lo, infer _Hi> ? never
  : typeof nonZeroBrand extends keyof T ? never // to plain `tsc` the mark is optional, and still there
  : typeof naturalBrand extends keyof T ? never
  : T extends number ? (T extends Finite ? never : number extends T ? never : true) // one number says nothing to check
  : T extends Integer<infer S> ? (S extends "u64" ? true : never) // checked against the size
  : T extends NonEmptyList<infer I> ? Undecodable<I, Seen | SameAs<T>, [...D, 0]>
  : T extends List<infer I> ? Undecodable<I, Seen | SameAs<T>, [...D, 0]>
  : T extends Array<infer I> ? Undecodable<I, Seen | SameAs<T>, [...D, 0]> // a tuple: a JSON array, part by part
  : T extends SomeCase<infer V> ? Undecodable<V, Seen | SameAs<T>, [...D, 0]>
  : T extends NoneCase<unknown> ? never
  : T extends Inert | AnyIO | Unit | ((...args: never) => unknown) ? true
  : {} extends T ? true
  : keyof T extends infer K ? K extends keyof T
    ? K extends "tag" ? (T[K] extends string | number | boolean ? never : true)
      : Telling<T, Whole, K> extends true ? never : Undecodable<T[K], Seen | SameAs<T>, [...D, 0]>
    : never : never;
declare function schema<T>(
  ...unable: [Undecodable<T>] extends [never] ? [] : [CompileError<"a schema needs records, unions, lists, options and plain values only">]
): Schema<T>;
