// TypeStrict: everything the language declares, for TypeScript and editors.
// Made from lang/prelude (do not edit; see lang/compiler/reference_test.go).
//
// Use it with no other library, in tsconfig.json:
//   { "compilerOptions": { "strict": true, "noLib": true, "noEmit": true, "types": [],
//       "moduleDetection": "force", "target": "es2024", "module": "preserve" },
//     "files": ["TypeStrict.d.ts"], "include": ["**/*.ts"] }
// "moduleDetection": "force" keeps each program's names to its own file.

// ======== bytes.d.ts ========

// Immutable bytes, for wire formats and binary files. Nothing is read out of range: what may
// not be there says Option.
interface Bytes extends Inert {
  length(): Int;
  at(index: Int): Option<Int>; // 0..255
  slice(from: Int, to: Int): Bytes; // clamped to what there is
  concat(other: Bytes): Bytes;
  indexOf(part: Bytes): Option<Int>;
  startsWith(part: Bytes): boolean;
  split(separator: Bytes): List<Bytes>;
  text(): Option<string>; // none unless it is UTF-8
  int16At(index: Int): Option<Int>; // big-endian, signed
  int32At(index: Int): Option<Int>;
  xor(other: Bytes): Bytes; // traps unless the lengths agree
  base64(): string;
  hex(): string;
}
declare const noBytes: Bytes;
declare function utf8(text: string): Bytes;
declare function byteOf(value: Byte): Bytes; // the type says it is one byte: nothing to check
// big-endian, signed and unsigned: the type says the number fits, so there is nothing to trap on
declare function int16be(value: Integer<"i16">): Bytes;
declare function word16be(value: Integer<"u16">): Bytes;
declare function int32be(value: Int32): Bytes;
declare function word32be(value: Integer<"u32">): Bytes;
declare function joinBytes(parts: List<Bytes>): Bytes;
declare function packBytes(items: List<Byte>): Bytes;
declare function fromBase64(text: string): Option<Bytes>;
declare function sha256(data: Bytes): Bytes;
declare function md5(data: Bytes): Bytes; // for old wire protocols, not for secrets
declare function hmacSha256(key: Bytes, data: Bytes): Bytes;
declare function pbkdf2Sha256(password: Bytes, salt: Bytes, rounds: Positive): Bytes; // 32 bytes
declare function randomBytes(count: Positive): IO<Bytes, never, "random">;
// Bytes from outside are still outside data: only a schema can make them a value.
declare function untrustedOf(data: Bytes): Untrusted;
// An environment variable as the text it is. (`environment` is for ones that hold JSON.)
declare function environmentText(name: string): IO<Option<string>, never, "env">;
// The words the program was started with, after its own name.
declare function programArguments(): IO<List<string>, never, "env">;

// ======== choose.d.ts ========

// Pattern matching as ML has it: nested patterns, literals, alternatives, guards, and a
// check that every value is handled and no case is dead. All of that is in these types.
//   match(expr)
//     .case({ tag: "add", l: { tag: "lit", n: 0 } }, ({ r }) => r)
//     .when({ tag: "lit" }, (v) => v.n.lt(0), (v) => v)   // a guard handles nothing for sure
//     .case(either({ tag: "lit" }, { tag: "neg" }), (v) => v)
//     .case({ tag: "add" }, (v) => v)
//     .end();                                                  // refused if a value is left over
// [transpiler] turns the chain into `if` statements.
declare const wildBrand: unique symbol;
interface Wild { readonly [wildBrand]: "wild" }
declare const anything: Wild;
declare const orBrand: unique symbol;
interface Or<P> { readonly [orBrand]: P }
declare function either<const A extends readonly AnyPattern[]>(...options: A): Or<A>;

type Literal = string | number | boolean;
type AnyPattern = Wild | Or<unknown> | Literal | { readonly [field: string]: AnyPattern } | readonly AnyPattern[];
// the parts a pattern names: of a tuple's, `[0, anything]`, the positions and not what an array has
type Parts__<P> = P extends readonly unknown[] ? Extract<keyof P, `${number}`> : keyof P;
// values of T that match P
type Matched<T, P> =
  P extends Wild ? T
  : P extends Or<infer A extends readonly unknown[]> ? Matched<T, A[number]>
  : T extends unknown ? (P extends Literal ? MatchLit<T, P> : MatchObj<T, P>) : never;
// A number pattern may meet a whole integer, never another literal: in an editor, where an
// integer is a marked `number`, `404` would otherwise count as one that `200` might match.
type MatchLit<T, P> = T extends P ? T : P extends T ? P : P extends number
  ? (T extends Integer<infer _S> ? (T extends number ? (`${number}` extends `${T}` ? T : never) : T) : never) : never;
type MatchObj<T, P> =
  false extends { [K in Parts__<P>]: K extends keyof T ? [Matched<T[K], P[K & keyof P]>] extends [never] ? false : true : false }[Parts__<P>]
    ? never
    : { readonly [K in keyof T]: K extends Parts__<P> ? Matched<T[K], P[K & keyof P]> : T[K] };
// values of T that P does not match
type Rest<T, P> =
  P extends Wild ? never
  : P extends Or<infer A> ? RestEach<T, A>
  : T extends unknown ? (P extends Literal ? RestLit<T, P> : RestObj<T, P>) : never;
// one alternative after another: what neither matches
type RestEach<T, A> = A extends readonly [infer H, ...infer More] ? RestEach<Rest<T, H>, More> : T;
type RestLit<T, P> = T extends P ? never : T;
type RestObj<T, P> =
  [MatchObj<T, P>] extends [never] ? T
  : { [K in Parts__<P>]: K extends keyof T
      ? [Rest<T[K], P[K & keyof P]>] extends [never] ? never : { readonly [J in keyof T]: J extends K ? Rest<T[K], P[K & keyof P]> : T[J] }
      : never }[Parts__<P>];

// a few words naming a value that nothing handles, for the message
type Describe<T, D extends 0[] = []> =
  D["length"] extends 2 ? "…"
  : T extends string | boolean ? `${T}`
  : T extends Integer<infer _S> ? "some number"
  : T extends { readonly tag: infer G extends string } ? G
  : T extends object ? DescribeFields<T, Extract<keyof T, string>, D> : "…";
type DescribeFields<T, K, D extends 0[]> = K extends keyof T & string ? `${K}=${Describe<T[K], [...D, 0]>}` : never;
type NotHandled<R> = CompileError<`a case is not handled: ${Describe<R>}`>;
interface Choosing<R, Out> {
  case<const P extends AnyPattern, O>(
    pattern: P & ([Matched<R, NoInfer<P>>] extends [never] ? CompileError<"this case can never match: it is covered above, or is not a shape of the value"> : unknown),
    then: (value: Matched<R, P>) => O,
  ): Choosing<Rest<R, P>, Out | O>;
  when<const P extends AnyPattern, O>(pattern: P, holds: (value: Matched<R, P>) => boolean, then: (value: Matched<R, P>) => O): Choosing<R, Out | O>;
  else<O>(then: ((value: R) => O) & ([R] extends [never] ? CompileError<"every case is already handled"> : unknown)): Out | O;
  end(this: [R] extends [never] ? Choosing<R, Out> : NotHandled<R>): Out;
}
declare function match<T>(value: T): Choosing<T, never>;

// ======== collections.d.ts ========

// More ways to work over collections. All of them are total: what could fail says Option.
type Positive = Natural<"i64"> & NonZero<"i64">;

interface List<T> {
  // Over numbers these are the compute kernels: straight loops over the flat array, shared
  // out over the processors when it is long. Integer overflow traps.
  sum(this: List<Int>): Int;
  sum(this: List<number>): number;
  minimum(this: List<Int>): Option<Int>;
  minimum(this: List<number>): Option<number>;
  maximum(this: List<Int>): Option<Int>;
  maximum(this: List<number>): Option<number>;
  mean(this: List<number>): Option<number>;
  sorted(): List<T>; // in the order of the data itself; `sortBy` takes another
  runningSum(this: List<Int>): List<Int>;
  runningSum(this: List<number>): List<number>;
  zipWith<U, R>(other: List<U>, join: (first: T, second: U) => R): List<R>; // as long as the shorter
  histogram(this: List<number>, low: number, high: number, bins: Positive): List<Int>; // outside [low, high) is left out
  last(): Option<T>;
  count(holds: (item: T) => boolean): Int;
  enumerate(): List<{ readonly index: Int; readonly item: T }>;
  chunk(size: Positive): List<List<T>>;
  takeWhile(holds: (item: T) => boolean): List<T>;
  unique(): List<T>; // sorted, each value once
  unique(order: Ord<T>): List<T>;
  partition(holds: (item: T) => boolean): { readonly matching: List<T>; readonly rest: List<T> };
  groupBy<K>(key: (item: T) => K): Dict<K, List<T>>;
  groupBy<K>(key: (item: T) => K, order: Ord<K>): Dict<K, List<T>>;
}
interface NonEmptyList<T> { min(order: Ord<T>): T }
// The first error wins; if there is none, all the values.
declare function collect<T, E>(results: List<Result<T, E>>): Result<List<T>, E>;
declare function somes<T>(options: List<Option<T>>): List<T>;
// Any data as text: records, unions and lists, all the way down. A secret cannot be shown, and
// neither can what holds functions.
declare function show<T>(value: T): string;

// ======== confine.d.ts ========

// What may leave a scope. A handle can only be used through an effect, so it is enough that
// the result holds no handle and no work waiting to run: then nothing can reach it again.
// This is a whitelist. Anything the walk does not recognise counts as a leak.
declare const inertBrand: unique symbol;
interface Inert { readonly [inertBrand]: true } // opaque library values that hold nothing
interface SameAs<in out T> { readonly same: (t: T) => T } // identity, not assignability

// `never` when T is plain data, `true` when it is not. Functions count by what they return.
type Leak<T, Seen = never, D extends 0[] = []> = T extends unknown ? LeakOne<T, Seen, D> : never; // split unions first
type LeakOne<T, Seen, D extends 0[]> =
  D["length"] extends 24 ? true : // P3: fail closed if recursion depth is exhausted
  SameAs<T> extends Seen ? never // recursive data: already being looked at
  : T extends Socket ? true
  : T extends HttpRoute<infer _F> ? true // holds its handler, and so whatever that captured
  : T extends Grammar<infer A> ? Leak<A, Seen | SameAs<T>, [...D, 0]> // P1: check Grammar BEFORE Inert so always(file) cannot smuggle handles
  : T extends string | number | boolean | Unit | Inert ? never
  : T extends AnyIO | STM<unknown> ? true
  : T extends (...args: never) => infer R ? Leak<R, Seen | SameAs<T>, [...D, 0]>
  : T extends List<infer I> ? Leak<I, Seen | SameAs<T>, [...D, 0]>
  : T extends Array<infer I> ? Leak<I, Seen | SameAs<T>, [...D, 0]>
  : T extends Vec<infer I, infer _N> ? Leak<I, Seen | SameAs<T>, [...D, 0]>
  : T extends Dict<infer K, infer V> ? Leak<K | V, Seen | SameAs<T>, [...D, 0]>
  : T extends SomeCase<infer V> ? Leak<V, Seen | SameAs<T>, [...D, 0]>
  : T extends NoneCase<unknown> ? never
  : T extends OkCase<infer V, unknown> ? Leak<V, Seen | SameAs<T>, [...D, 0]>
  : T extends ErrCase<unknown, infer E> ? Leak<E, Seen | SameAs<T>, [...D, 0]>
  : T extends import("std/secrets").Secret<infer V> ? Leak<V, Seen | SameAs<T>, [...D, 0]>
  : T extends Stream<infer I, infer _L> ? Leak<I, Seen | SameAs<T>, [...D, 0]> // its functions are pure: only items matter
  : T extends Abstract<infer R, infer _N> ? Leak<R, Seen | SameAs<T>, [...D, 0]> // sealed, but still held
  // `infer`, not `unknown`: a channel is invariant, so `Channel<string>` is no `Channel<unknown>`
  : T extends Channel<infer _C> ? never // its contents were checked when it was made
  : T extends Ref<infer _R> ? never
  : {} extends T ? true // `{}` and `object` could be hiding anything
  : keyof T extends infer K ? K extends keyof T ? K extends typeof atKind ? never : Leak<T[K], Seen | SameAs<T>, [...D, 0]> : never : never;

// Intersected with an argument: the call is refused, with this message, when something leaks.
// P14: check Leak<E> even when A is not yet inferred (unknown).
type Confined<A, E> =
  unknown extends A
    ? (unknown extends E ? unknown : [Leak<E>] extends [never] ? unknown : CompileError<"only plain data may leave a scope: this result could still reach a handle or run work">)
  : [Leak<A> | Leak<E>] extends [never] ? unknown
  : CompileError<"only plain data may leave a scope: this result could still reach a handle or run work">;
type PlainData<T> =
  unknown extends T ? unknown
  : [Leak<T>] extends [never] ? unknown : CompileError<"only plain data can be stored: no handles and no unrun work">;
// Data with no functions at all, which can be compared, shown and decoded.
type Opaque<T, Seen = never, D extends 0[] = []> = T extends unknown ? OpaqueOne<T, Seen, D> : never;
type OpaqueOne<T, Seen, D extends 0[]> =
  D["length"] extends 24 ? never : // non-regular recursive data (e.g. Deep<List<T>>) terminates here; compiler isData + runtime structural() also enforce data-only
  SameAs<T> extends Seen ? never
  : T extends string | number | boolean | Unit | Integer<infer _S> ? never
  : T extends Refined<infer B, infer _N> ? Opaque<B, Seen | SameAs<T>, [...D, 0]> // a checked value is what it holds
  : T extends Abstract<infer R, infer _N> ? Opaque<R, Seen | SameAs<T>, [...D, 0]> // and a sealed one
  : T extends (...args: never) => unknown ? true
  : T extends List<infer I> ? Opaque<I, Seen | SameAs<T>, [...D, 0]>
  : T extends Array<infer I> ? Opaque<I, Seen | SameAs<T>, [...D, 0]> // a tuple is its parts, not its iterator
  : T extends Dict<infer K, infer V> ? Opaque<K | V, Seen | SameAs<T>, [...D, 0]>
  : T extends Vec<infer I, infer _N> ? Opaque<I, Seen | SameAs<T>, [...D, 0]>
  : T extends SomeCase<infer V> ? Opaque<V, Seen | SameAs<T>, [...D, 0]>
  : T extends NoneCase<unknown> ? never
  : T extends OkCase<infer V, unknown> ? Opaque<V, Seen | SameAs<T>, [...D, 0]>
  : T extends ErrCase<unknown, infer E> ? Opaque<E, Seen | SameAs<T>, [...D, 0]>
  : T extends Bytes ? never // bytes are data, though the library makes them
  : T extends Inert | AnyIO ? true
  : {} extends T ? true
  // a kind's mark is for `tsc` alone: no value has it
  : keyof T extends infer K ? K extends keyof T ? K extends typeof atKind ? never : Opaque<T[K], Seen | SameAs<T>, [...D, 0]> : never : never;

// ======== core.d.ts ========

// The language's standard library. Programs are checked with `noLib`: nothing from
// JavaScript exists unless it is declared in this folder.
// [transpiler] marks a rule tsc cannot enforce; the transpiler must.

// Names the TypeScript compiler insists on. Array needs an index for `...rest` parameters.
// iterable, which is what `tsc` asks before a tuple is taken apart with `[a, b]`
interface Array<T> { readonly [index: number]: T; readonly length: number; [Symbol.iterator](): Iterator<T, undefined, undefined> }
interface Boolean {}
interface CallableFunction extends Function {}
declare const functionBrand: unique symbol;
interface Function { readonly [functionBrand]: true } // not empty, or every object could be called
interface IArguments {}
interface NewableFunction extends Function {}
interface Object {}
interface RegExp {}

type NoInfer<T> = intrinsic;
type Extract<T, U> = T extends U ? T : never;
type Exclude<T, U> = T extends U ? never : T;
type Pick<T, K extends keyof T> = { readonly [P in K]: T[P] };
type Readonly<T> = { readonly [P in keyof T]: T[P] };

// A function with nothing to say returns Unit, never void or undefined.
// P2: brand Unit so `{ tag: "unit", r: file }` cannot impersonate Unit in LeakOne/OpaqueOne.
declare const unitBrand: unique symbol;
interface Unit { readonly [unitBrand]: true; readonly tag: "unit" }
declare const unit: Unit;
// Throwing a value away is something a program has to say.
declare function ignore(value: {}): Unit;

// The only way to take a union apart: one arm per case, no more, no less.
type Arms<U extends { readonly tag: string }, R> = {
  readonly [K in U["tag"]]: (found: Extract<U, { readonly tag: K }>) => R;
};
// The result is computed from the arms themselves: TypeScript cannot infer a result type
// through the mapped type above, so the arms are inferred whole and then taken apart.
// A literal in the contextual type keeps `tag: "green"` from widening to string.
type AnyTag = "" | (string & {});
interface Tagged { readonly tag: AnyTag; readonly [field: string]: ArmValue }
// `{} | null | undefined` lets an arm give a type parameter, which `tsc` holds could be anything
type ArmValue = Tagged | string | number | boolean | object | {} | null | undefined; // nested literals stay literal
type ResultOf<A> = { [K in keyof A]: A[K] extends (found: never) => infer R ? R : never }[keyof A];
// Some of the cases, and `_` for the rest.
type SomeArms<U extends { readonly tag: string }, R> = {
  readonly [K in U["tag"]]?: (found: Extract<U, { readonly tag: K }>) => R;
} & { readonly _: (found: U) => R };
// `match` with a `_` arm is read as this, so that each form has one signature and its
// mistakes are reported against it.
declare function __match<U extends { readonly tag: string }, A extends SomeArms<U, ArmValue>>(
  value: U, arms: A & { readonly [K in Exclude<keyof A, U["tag"] | "_">]: never }
    & (string extends U["tag"] ? CompileError<"`match` needs a union whose `tag` values are literals"> : unknown),
): ResultOf<A>;
declare function match<U extends { readonly tag: string }, A extends Arms<U, ArmValue>>(
  value: U, arms: A & { readonly [K in Exclude<keyof A, U["tag"]>]: never }
    & (string extends U["tag"] ? CompileError<"`match` needs a union whose `tag` values are literals"> : unknown),
): ResultOf<A>;
declare function absurd(impossible: never): never;

// ======== data.d.ts ========

type SomeOf<R> = R extends SomeCase<infer U> ? U : never;
type OkOf<R> = R extends OkCase<infer U, unknown> ? U : never;
type ErrOf<R> = R extends ErrCase<unknown, infer E> ? E : never;
type ItemOf<R> = R extends List<infer U> ? U : never;
// Absence and failure are values. There is no null, no undefined and no exception.
declare const optionBrand: unique symbol;
interface OptionMethods<T> {
  readonly [optionBrand]: true;
  map<U>(f: (value: T) => U): Option<U>;
  andThen<R extends Option<unknown>>(f: (value: T) => R): Option<SomeOf<R>>;
  orElse(fallback: T): T;
}
interface SomeCase<T> extends OptionMethods<T> { readonly tag: "some"; readonly value: T;
  [Symbol.iterator](): Generator<DoAbsent, T, unknown>;
}
interface NoneCase<T> extends OptionMethods<T> { readonly tag: "none";
  [Symbol.iterator](): Generator<DoAbsent, T, unknown>;
}
type Option<T> = SomeCase<T> | NoneCase<T>;
declare function some<T>(value: T): Option<T>;
// `never` where nothing says: a bare `none()` stands for an option of anything, as in an arm
declare function none<T = never>(): Option<T>;

declare const resultBrand: unique symbol;
interface ResultMethods<T, E> {
  readonly [resultBrand]: true;
  map<U>(f: (value: T) => U): Result<U, E>;
  andThen<R extends Result<unknown, unknown>>(f: (value: T) => R): Result<OkOf<R>, E | ErrOf<R>>;
  mapError<E2>(f: (error: E) => E2): Result<T, E2>;
}
interface OkCase<T, E> extends ResultMethods<T, E> { readonly tag: "ok"; readonly value: T;
  [Symbol.iterator](): Generator<DoFail<E>, T, unknown>;
}
interface ErrCase<T, E> extends ResultMethods<T, E> { readonly tag: "err"; readonly error: E;
  [Symbol.iterator](): Generator<DoFail<E>, T, unknown>;
}
type Result<T, E> = OkCase<T, E> | ErrCase<T, E>;
declare function ok<T, E = never>(value: T): Result<T, E>;
declare function err<const E, T = never>(error: E): Result<T, E>; // const: a tag stays itself inside an arm

// ---- immutable collections. No index operator, so no out-of-range read. ----
declare const listBrand: unique symbol;
interface List<T> {
  readonly [listBrand]: () => T;
  len(): Int;
  get(index: Int): Option<T>;
  at(index: Int): T; // where the index is known to be good; traps when it is not
  append(item: T): NonEmptyList<T>;
  concat(other: List<T>): List<T>;
  map<U>(f: (item: T) => U): List<U>;
  flatMap<R extends List<unknown>>(f: (item: T) => R): List<ItemOf<R>>;
  filter(keep: (item: T) => boolean): List<T>;
  find(wanted: (item: T) => boolean): Option<T>;
  fold<A>(start: A, step: (total: A, item: T) => A): A;
  sortBy(order: Ord<T>): List<T>;
  reverse(): List<T>;
  nonEmpty(): Option<NonEmptyList<T>>; // the one check that unlocks head()
  take(count: Int): List<T>;
  // a changed copy, made in one go; where there is no such index, nothing is changed
  set(index: Int, value: T): List<T>;
  insertAt(index: Int, value: T): List<T>; // before `index`; past either end, at that end
  removeAt(index: Int): List<T>;
  swap(first: Int, second: Int): List<T>;
  update(index: Int, change: (value: T) => T): List<T>;
  dropLast(): List<T>; // the empty list stays empty
  drop(count: Int): List<T>;
  zip<U>(other: List<U>): List<{ readonly first: T; readonly second: U }>;
  all(holds: (item: T) => boolean): boolean;
  any(holds: (item: T) => boolean): boolean;
}
interface NonEmptyList<T> extends List<T> {
  head(): T;
  reduce(step: (total: T, item: T) => T): T;
  max(order: Ord<T>): T;
}
declare function list<T>(...items: T[]): List<T>;
declare function filled<T>(count: Natural, value: T): List<T>; // the same value, `count` times
declare function generate<T>(count: Natural, at: (index: Int) => T): List<T>;
declare function nonEmpty<T>(first: T, ...rest: T[]): NonEmptyList<T>;
declare function join(parts: List<string>, separator: string): string;

declare const mapBrand: unique symbol;
// P5: K is invariant so Dict<Positive, V> cannot widen to Dict<Int, V> and call Ord<Positive> on 0.
interface Dict<in out K, V> {
  readonly [mapBrand]: (key: K) => [K, V];
  get(key: K): Option<V>;
  set(key: K, value: V): Dict<K, V>;
  remove(key: K): Dict<K, V>;
  keys(): List<K>;
  size(): Int;
  firstKey(): Option<K>; // the smallest, in O(log n): a priority queue
  lastKey(): Option<K>;
  floorKey(key: K): Option<K>; // the greatest not above `key`
  ceilingKey(key: K): Option<K>; // the smallest not below it
  keysBetween(low: K, high: K): List<K>; // both included
  fold<A>(start: A, step: (total: A, key: K, value: V) => A): A; // in key order, with no list made
}
// Keys are kept in the order of their data, or in an order given.
declare function dict<K, V>(): Dict<K, V>;
declare function dict<K, V>(order: Ord<K>): Dict<K, V>;

// ---- length-indexed vectors: an index is a proof that it is in range. ----
declare const vecBrand: unique symbol;
declare const finBrand: unique symbol;
interface Vec<T, N extends number> {
  readonly [vecBrand]: (length: N) => N; // invariant: two unknown lengths never mix
  nth<I extends number>(index: I & LiteralOne<I> & LiteralOne<N> & Below<I, N>): T; // literal index into a literal length
  check(index: Int): Option<Fin<N>>; // one run-time check yields the proof
  get(index: Fin<N>): T; // cannot fail
  map<U>(f: (item: T) => U): Vec<U, N>;
  zip<U>(other: Vec<U, N>): Vec<{ readonly first: T; readonly second: U }, N>;
  sameLength<M extends number>(other: Vec<T, M>): Option<Vec<T, N>>;
  toList(): List<T>;
}
interface Fin<N extends number> extends Inert { readonly [finBrand]: (length: N) => N }
type Below<I extends number, N extends number, C extends 0[] = []> =
  number extends I ? never : number extends N ? never
  : C["length"] extends N ? never : C["length"] extends I ? unknown : Below<I, N, [...C, 0]>;
// A length must be one number: of `Vec<T, 1 | 2>` neither index would be proved.
type OneLength<N extends number> = number extends N ? CompileError<"the length must be one known number"> : LiteralOne<N>;
declare function vec<A extends unknown[]>(...items: [...A] & NoInfer<OneLength<A["length"]>>): Vec<A[number], A["length"]>;
// A list of run-time length gets a length type that exists only inside `use`.
declare function withVec<T, R>(items: List<T>, use: <N extends number>(v: Vec<T, N>) => R): R;

// ---- text ----
interface String {
  length(): Int; // in characters
  contains(part: string): boolean;
  split(separator: string): List<string>;
  trim(): string;
  parseInt(): Option<Int>;
  parseFloat(): Option<Finite>;
  toUpperCase(): string;
  startsWith(prefix: string): boolean;
  replace(from: string, to: string): string;
  toLowerCase(): string;
  endsWith(suffix: string): boolean;
  indexOf(part: string): Option<Int>; // counted in characters
  slice(from: Int, to: Int): string; // in characters, clamped to what there is
}

// A list seen as ML sees it, so that it can be matched: nothing, or a head and a tail.
type ListView<T> = { readonly tag: "nil" } | { readonly tag: "cons"; readonly head: T; readonly tail: List<T> };
declare function view<T>(list: List<T>): ListView<T>; // no copy

// ======== design.d.ts ========

// Records changed by path, checks that report every failure, work run side by side, properties
// tried on generated values, and holes.

// ---- a field deep inside, replaced ----
// `field(order, (o) => o.buyer.address.city).set("Pune")` is `order` with that one field changed,
// and `.update((was) => ...)` works the new value out of the old. The path is fields and tuple
// positions only, so what it names is known while compiling.
interface FieldOf__<S, F> {
  set(value: F): S;
  update(change: (was: F) => F): S;
}
declare function field<S, F>(whole: S, path: (from: S) => F): FieldOf__<S, F>;

// ---- every failure, not only the first ----
type OkPart__<P> = P extends { readonly tag: "ok"; readonly value: infer V } ? V : never;
type ErrPart__<P> = P extends { readonly tag: "err"; readonly error: infer E } ? E : never;
// `validate({ name: checkName(x), age: checkAge(y) })`: the values of all, or the errors of all
// that failed, in the order written.
declare function validate<R extends { readonly [name: string]: { readonly tag: "ok" | "err" } }>(parts: R): Result<
  { readonly [K in keyof R]: OkPart__<R[K]> },
  List<{ [K in keyof R]: ErrPart__<R[K]> }[keyof R]>>;

// ---- by name, at the same time ----
type IOParts__<W> = W extends { readonly [ioBrand]: () => infer P } ? P : never;
type IOValue__<W> = IOParts__<W> extends readonly [infer A, infer _E, infer _F] ? A : never;
type IOError__<W> = IOParts__<W> extends readonly [infer _A, infer E, infer _F] ? E : never;
type IOEffect__<W> = IOParts__<W> extends readonly [infer _A, infer _E, infer F] ? Extract<F, Effect> : never;
// `together({ user: fetchUser, orders: fetchOrders })` runs both and gives `{ user, orders }`.
// the constraint says little on purpose: an `IO` here would be the context `pure(1)` is typed in,
// which would make its value unknown
declare function together<R extends { readonly [name: string]: object }>(parts: R): IO<
  { readonly [K in keyof R]: IOValue__<R[K]> },
  { [K in keyof R]: IOError__<R[K]> }[keyof R],
  { [K in keyof R]: IOEffect__<R[K]> }[keyof R] | "task">;

// ---- a property, tried on values made from the type ----
// `counterexample((n: Int) => n + 0 === n)` is `none()` when the property held every time, and
// otherwise a value it failed for, the smallest met. The same program tries the same values.
// The values are those a `schema<T>` could read, so T has its restrictions: a function or a
// sealed type cannot be made up from the outside. A mark such as `NonZero` is held to.
declare function counterexample<T>(
  holds: (value: T) => boolean,
  ...unable: [Undecodable<T>] extends [never] ? [] : [CompileError<"`counterexample` cannot make up values of this type">]
): Option<T>;

// ---- a hole ----
// `hole<Int>()` stands for code not yet written: compiling stops, saying what is needed there
// and what is in reach.
declare function hole<T>(): T;

// ======== do.d.ts ========

// Do-notation: `Do(function* () { ... })`. `yield*` names the result of a step; the checker
// collects what every step can fail with and which effects it uses into one union, with no
// annotation.
//   const work = Do(function* () { const text = yield* file.readText(); return text.trim(); });
// What a block is, its steps say: a transaction, an `IO`, a `Result` or an `Option`. A
// `Result` may be stepped through in an `IO` block; where only `Result` steps stand and an
// `IO` is expected, it is one. In `result` and `option` blocks `yield*` is the early return
// of Rust's `?`.
// The compiler reads `do` as `__`, says which of the four it is, and only then has it
// checked. [transpiler] compiles each to straight-line code.
interface SymbolConstructor { readonly iterator: unique symbol }
declare var Symbol: SymbolConstructor;
interface Symbol {}
interface IteratorYieldResult<Y> { readonly done?: false; readonly value: Y }
interface IteratorReturnResult<R> { readonly done: true; readonly value: R }
type IteratorResult<T, R> = IteratorYieldResult<T> | IteratorReturnResult<R>;
interface Iterator<T, R, N> { next(...args: [] | [N]): IteratorResult<T, R> }
interface Iterable<T, R, N> { [Symbol.iterator](): Iterator<T, R, N> }
interface IterableIterator<T, R, N> extends Iterator<T, R, N> { [Symbol.iterator](): IterableIterator<T, R, N> }
interface IteratorObject<T, R, N> extends Iterator<T, R, N> { [Symbol.iterator](): IteratorObject<T, R, N> }
interface Generator<T, R, N> extends IteratorObject<T, R, N> { [Symbol.iterator](): Generator<T, R, N> }

// What a step leaves behind in the generator's type.
interface DoIO<out E, out F extends Effect> { readonly doIO: () => [E, F] }
interface DoFail<out E> { readonly doFail: () => E }
interface DoAbsent { readonly doAbsent: true }
interface DoSTM { readonly doSTM: true }
type DoErrors<Y> = Y extends DoIO<infer E, Effect> ? E : Y extends DoFail<infer E> ? E : never;
type DoEffects<Y> = Y extends DoIO<unknown, infer F> ? F : never;

interface Unresolved { readonly unresolved: Unit }
declare function __<A>(body: () => Generator<unknown, A, unknown>): Unresolved; // not yet named
declare function __io<Y extends DoIO<unknown, Effect> | DoFail<unknown>, A>(
  body: () => Generator<Y, A, unknown>,
): IO<A, DoErrors<Y>, DoEffects<Y>>;
declare function __result<Y extends DoFail<unknown>, A>(body: () => Generator<Y, A, unknown>): Result<A, DoErrors<Y>>;
declare function __option<Y extends DoAbsent, A>(body: () => Generator<Y, A, unknown>): Option<A>;
declare function __transaction<Y extends DoSTM, A>(body: () => Generator<Y, A, unknown>): STM<A>;

// ======== effects.d.ts ========

// Every effect is a value of type IO. Nothing in the library acts when called, so a
// function whose type has no IO cannot perform any: tsc enforces purity by itself.
type BuiltinEffect = "console" | "fs" | "net" | "clock" | "random" | "env" | "task";
// An effect is one of those, or a service that still has to be provided.
type Effect = BuiltinEffect | Uses<string, unknown>;

declare const ioBrand: unique symbol;
type AnyIO = IO<unknown, unknown, Effect>;
type ValueOf<R> = R extends IO<infer A, unknown, Effect> ? A : never;
type ErrorOf<R> = R extends IO<unknown, infer E, Effect> ? E : never;
type EffectOf<R> = R extends IO<unknown, unknown, infer F> ? F : never;
// covariant in all three: an `IO` that never gives a value stands where any value is wanted
interface IO<out A, out E = never, out F extends Effect = never> {
  readonly [ioBrand]: () => [A, E, F]; // result, typed errors, effects used
  map<B>(f: (value: A) => B): IO<B, E, F>;
  andThen<R extends AnyIO>(f: (value: A) => R): IO<ValueOf<R>, E | ErrorOf<R>, F | EffectOf<R>>;
  mapError<E2>(f: (error: E) => E2): IO<A, E2, F>;
  // where this one never gives a value, as a server does not, the handler says what is given
  // read through `this`: a choice between two effects, `c ? fail(e) : pure(v)`, then has one signature
  recover<V, W, G extends Effect, R extends IO<[V] extends [never] ? unknown : V, unknown, Effect>>(
    this: IO<V, W, G>, f: (error: W) => R): IO<[V] extends [never] ? ValueOf<R> : V, ErrorOf<R>, G | EffectOf<R>>;
  attempt(): IO<Result<A, E>, never, F>;
  [Symbol.iterator](): Generator<DoIO<E, F>, A, unknown>; // `yield*` in `io`
}
declare function pure<A>(value: A): IO<A>;
declare function fail<const E>(error: E): IO<never, E>; // const: a literal stays itself inside a do-block
declare function forEach<T, B, E, F extends Effect>(items: List<T>, f: (item: T) => IO<B, E, F>): IO<List<B>, E, F>;

// The program. All errors must be handled before it: E is `never`.
// An `IO` with nothing left unprovided, or a plain value, which is printed.
type Main = IO<Unit, never, BuiltinEffect> | Printable;

// ---- console, clock, random, environment ----
// Text, floats, booleans, and whatever says what it is: every integer does.
// P5: brand Showable so plain records `{ show: () => "hi" }` cannot impersonate native Showable values.
declare const showableBrand: unique symbol;
interface Showable { readonly [showableBrand]: true; show(): string }
type Printable = string | number | boolean | Showable;
// Each value's own type is read first and only then asked to be printable: asked for up front,
// `Printable` would be what a whole number in the call takes itself to be.
declare function print<V extends unknown[]>(...values: V & { [K in keyof V]: V[K] extends Printable ? V[K] : Printable }): IO<Unit, never, "console">;
declare function readLine(): IO<Option<Untrusted>, never, "console">;
declare function now(): IO<Int, never, "clock">;
declare function sleep(millis: Natural): IO<Unit, never, "clock">;
declare function randomBelow(limit: Positive): IO<Int, never, "random">; // a number from 0 up to, not including, `limit`
declare function environment(name: string): IO<Option<Untrusted>, never, "env">;

// ---- files. A handle lives only inside `use`; there is no close() to forget or repeat. ----
type FileError = { readonly tag: "notFound" } | { readonly tag: "denied" } | { readonly tag: "io"; readonly reason: string };
declare const fileBrand: unique symbol;
interface Reader {
  readonly [fileBrand]: "reader";
  read(): IO<Untrusted, FileError, "fs">; // for a Schema
  readText(): IO<string, FileError, "fs">;
}
interface Writer extends Reader {
  write(text: string): IO<Unit, FileError, "fs">;
  append(text: string): IO<Unit, FileError, "fs">;
}
declare function reading<A, E, F extends Effect>(
  path: string & NoInfer<Confined<A, E>>, use: (file: Reader) => IO<A, E, F>,
): IO<A, E | FileError, F | "fs">;
// Like `writing`, but what the file holds stays: for logs.
declare function appending<A, E, F extends Effect>(
  path: string & NoInfer<Confined<A, E>>, use: (file: Writer) => IO<A, E, F>,
): IO<A, E | FileError, F | "fs">;
declare function writing<A, E, F extends Effect>(
  path: string & NoInfer<Confined<A, E>>, use: (file: Writer) => IO<A, E, F>,
): IO<A, E | FileError, F | "fs">;

declare function exists(path: string): IO<boolean, FileError, "fs">;
declare function remove(path: string): IO<Unit, FileError, "fs">;
declare function listFiles(directory: string): IO<List<string>, FileError, "fs">; // sorted
// Folds over the lines of a file, holding one line at a time.
declare function foldLines<A>(path: string, start: A, step: (total: A, line: string) => A): IO<A, FileError, "fs">;

// ---- network ----
type NetError = { readonly tag: "unreachable" } | { readonly tag: "timeout" } | { readonly tag: "status"; readonly code: Int };
declare const port: Refinement<Int, "Port">;
interface Request { readonly method: string; readonly path: string; readonly body: Untrusted }
interface Response { readonly status: Int; readonly body: string }
declare function get(url: string): IO<Untrusted, NetError, "net">;
declare function post(url: string, body: string): IO<Untrusted, NetError, "net">;
// A server on a free local port that lives exactly as long as `use` runs.
declare function withServer<A, E, F extends Effect, G extends Effect>(
  handle: (request: Request) => IO<Response, never, F>, use: (url: string) => IO<A, E, G>,
): IO<A, E | NetError, F | G | "net">;
declare function serve<F extends Effect>(
  on: Refined<Int, "Port">, handle: (request: Request) => IO<Response, never, F>,
): IO<never, NetError, F | "net">;

// ---- concurrency: goroutines that cannot outlive their scope ----
interface Fiber<A, E> {
  readonly [fileBrand]: "fiber";
  join(): IO<A, E, "task">;
}
interface Scope {
  readonly [fileBrand]: "scope";
  fork<A, E, F extends Effect>(work: IO<A, E, F>): IO<Fiber<A, E>, never, F | "task">;
}
declare function scoped<A, E, F extends Effect>(
  body: ((scope: Scope) => IO<A, E, F>) & NoInfer<Confined<A, E>>,
): IO<A, E, F | "task">;
declare function both<A, B, E1, E2, F1 extends Effect, F2 extends Effect>(
  first: IO<A, E1, F1>, second: IO<B, E2, F2>,
): IO<{ readonly first: A; readonly second: B }, E1 | E2, F1 | F2 | "task">;
declare function parallel<T, B, E, F extends Effect>(items: List<T>, f: (item: T) => IO<B, E, F>): IO<List<B>, E, F | "task">;

declare const channelBrand: unique symbol;
interface Channel<T> {
  readonly [channelBrand]: () => T;
  readonly send: (value: T) => IO<Unit, { readonly tag: "closed" }, "task">;
  receive(): IO<Option<T>, never, "task">; // none once closed and drained
  close(): IO<Unit, never, "task">;
}
declare function channel<T>(capacity: Natural & PlainData<T>): IO<Channel<T>, never, "task">;
// Go's select over receives: the first channel with a value (or closed) wins.
declare function select<T, A, E, F extends Effect>(
  channels: List<Channel<T>>, then: (value: Option<T>, index: Int) => IO<A, E, F>,
): IO<A, E, F | "task">;
declare function timeout<A, E, F extends Effect>(millis: Natural, work: IO<A, E, F>): IO<Option<A>, E, F | "clock" | "task">;

// ---- shared state: transactions. IO cannot be sequenced inside one. ----
declare const stmBrand: unique symbol;
interface STM<A> {
  readonly [stmBrand]: () => A;
  map<B>(f: (value: A) => B): STM<B>;
  andThen<B>(f: (value: A) => STM<B>): STM<B>;
  [Symbol.iterator](): Generator<DoSTM, A, unknown>; // `yield*` in `transaction`
}
declare const refBrand: unique symbol;
interface Ref<T> {
  readonly [refBrand]: () => T;
  read(): STM<T>;
  readonly write: (value: T) => STM<Unit>;
  readonly update: (f: (value: T) => T) => STM<Unit>;
}
declare function done<A>(value: A): STM<A>;
declare function retry<A>(): STM<A>; // wait until something read has changed
declare function atomically<A>(transaction: STM<A>): IO<A, never, "task">;

// ---- services: what code needs and does not build itself ----
// `log.use` gives the implementation and records in the effects that one is needed. The
// requirement is passed up by ordinary inference, `provide` removes it, and `main` accepts
// none, so a program that runs has every service supplied: nothing is looked up and missed.
//   type Log = { readonly line: (text: string) => IO<Unit, never, "console"> };
//   const log = service<Log, "log">("log");
//   const work = log.use.andThen((l) => l.line("hi"));   // IO<Unit, never, Uses<"log", Log> | "console">
//   export const main: Main = log.provide({ line: (t) => print(t) }, work);
declare const usesBrand: unique symbol;
declare const serviceBrand: unique symbol;
interface Uses<Name extends string, S> { readonly [usesBrand]: () => [Name, S] }
type Without<F, Name extends string> = F extends Uses<Name, unknown> ? never : F;
// `in out` on BOTH Name and S (P5, C11): prevents widening Service<"db", Int> to Service<string, Int>
// or Service<"d", NonZero> to Service<"d", Int>.
interface Service<in out Name extends string, in out S> extends Inert {
  readonly [serviceBrand]: (name: Name, s: S) => [Name, S];
  readonly use: IO<S, never, Uses<Name, S>>;
  provide<A, E, F extends Effect>(implementation: S, work: IO<A, E, F>): IO<A, E, Without<F, Name>>;
}
// [transpiler] each Name is defined exactly once, so one service cannot satisfy another.
declare function service<S, Name extends string>(name: Name): Service<Name, S>;

// ======== files.d.ts ========

// Binary access and the tree of files. Paths stay inside the directory the program runs in.
interface Reader { readBytes(): IO<Bytes, FileError, "fs"> }
interface Writer {
  writeBytes(data: Bytes): IO<Unit, FileError, "fs">;
  appendBytes(data: Bytes): IO<Unit, FileError, "fs">;
}
declare function makeDirectory(path: string): IO<Unit, FileError, "fs">; // and its parents
declare function renameFile(from: string, to: string): IO<Unit, FileError, "fs">; // replaces `to` at once
declare function fileSize(path: string): IO<Int, FileError, "fs">;
declare function modifiedAt(path: string): IO<import("std/time").Instant, FileError, "fs">;

// ======== kernels.d.ts ========

// A matrix of floats whose shape is in its type, so a product of the wrong shapes is refused.
declare const gridBrand: unique symbol;
interface Grid<in out R extends number, in out C extends number> extends Inert {
  readonly [gridBrand]: (rows: R, columns: C) => [R, C];
  at(row: Int, column: Int): Option<number>;
  mul<K extends number>(other: Grid<C, K>): Grid<R, K>;
  plus(other: Grid<R, C>): Grid<R, C>;
  transposed(): Grid<C, R>;
  sum(): number;
  cells(): List<number>; // row after row
}
declare function gridOf<R extends number, C extends number>(
  rows: R & NoInfer<OneLength<R>>, columns: C & NoInfer<OneLength<C>>, at: (row: Int, column: Int) => number,
): Grid<R, C>;

// ======== logic.d.ts ========

// Logic programming: say what holds and ask what satisfies it. A `Term<T>` stands for a T that
// may not be known yet. Terms are typed, so a relation cannot mix a name with a number.
// A relation that refers to itself does so under `fresh` or `delayed`, which wait to be asked.
// Imported by name: `import { ... } from "std/logic"`.
declare module "std/logic" {
  const termBrand: unique symbol;
  const goalBrand: unique symbol;
  interface Term<in out T> extends Inert { readonly [termBrand]: (value: T) => T }
  interface Goal extends Inert { readonly [goalBrand]: true }
  function known<T>(schema: Schema<T>, value: T): Term<T>;
  function word<const S extends string>(text: S): Term<S>;
  function num(value: Int): Term<Int>;
  function flag(value: boolean): Term<boolean>;
  // a record, or one case of a union: fields<Expr>({ tag: word("add"), l: x, r: y })
  function fields<T>(parts: { readonly [K in keyof T]: Term<T[K]> }): Term<T>;
  function emptyList<T>(): Term<List<T>>;
  function prepend<T>(head: Term<T>, tail: Term<List<T>>): Term<List<T>>;
  function same<T>(one: Term<T>, other: Term<NoInfer<T>>): Goal;
  function allOf(...goals: Goal[]): Goal; // in order, left to right
  function anyOf(...goals: Goal[]): Goal; // every branch gets its turn
  function fresh<T>(use: (unknown: Term<T>) => Goal): Goal;
  function delayed(goal: () => Goal): Goal;
  // an ordinary test on a term, which the goals before it must have determined
  function holds<T>(term: Term<T>, schema: Schema<T>, test: (value: T) => boolean): Goal;
  // Up to `most` answers. `err` when `effort` steps ran out first, with what was found by then.
  function solve<T>(
    schema: Schema<T>, most: Positive, effort: Positive, query: (answer: Term<T>) => Goal,
  ): Result<List<T>, List<T>>;

  // ---- Datalog: everything that follows from the facts ----
  // `step` derives from what is new; it runs until nothing new appears. The result is sorted,
  // each fact once, and reaching it does not depend on the order of the rules.
  function fixpoint<T>(order: Ord<T>, seed: List<T>, step: (known: List<T>, fresh: List<T>) => List<T>): List<T>;
  // Every pair of a left and a right with the same key.
  function joinOn<A, B, K, C>(
    order: Ord<K>, left: List<A>, right: List<B>, leftKey: (a: A) => K, rightKey: (b: B) => K, combine: (a: A, b: B) => C,
  ): List<C>;
}

// ======== math.d.ts ========

// Mathematics on `number`, which is an IEEE double.
interface Number {
  sqrt(): number; abs(): number; floor(): number; ceil(): number; round(): number; trunc(): number; sin(): number; cos(): number; tan(): number; asin(): number; acos(): number; atan(): number; exp(): number; log(): number;
  pow(exponent: number): number;
  atan2(x: number): number; // the receiver is y
  min(other: number): number;
  max(other: number): number;
  toInt(): Option<Int>; // the whole part; none for NaN and what no Int holds
  toFixed(digits: Int): string;
}

// ======== numbers.d.ts ========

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

// ======== parse.d.ts ========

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
  D["length"] extends 24 ? true : // P3: fail closed if recursion depth is exhausted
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

// ======== parsing.d.ts ========

// A regular expression, checked while compiling; `parse` reads a whole text and `find` the
// first part of one that matches, giving the named groups as fields.
//   const date = regex("(?<year>\\d{4})-(?<month>\\d\\d)");   date.parse("2026-12-27")
// The syntax is Go's (RE2): no back references, so every match takes time linear in the text.
// A group of digits is an `Int` (the match fails if it does not fit), a group that may take
// no part is an `Option`. The compiler reads the literal and writes the type of the fields.
interface Regex<T> extends Inert {
  readonly parse: (text: string) => Option<T>;
  readonly find: (text: string) => Option<T>;
}
declare function __regex<T>(pattern: string): Regex<T>;

// ---- lexers ----
// `lexer({ number: "\\d+", name: "[a-z]+", space: skip(" +") })`. The longest match wins, and
// of two rules matching as much, the one written first: keywords go before names. What `skip`
// rules match is left out. The compiler builds one automaton from the rules, and refuses a
// rule that could match nothing or can never win.
declare const skipBrand: unique symbol;
interface SkipRule { readonly [skipBrand]: true }
type LexRules = { readonly [kind: string]: string | SkipRule };
type KindsOf<R> = { [K in keyof R]: R[K] extends SkipRule ? never : K }[keyof R] & string;
type Lexeme<K extends string = string> = { readonly kind: K; readonly text: string; readonly at: Int; readonly line: Int; readonly column: Int };
type ParseError = { readonly line: Int; readonly column: Int; readonly expected: List<string>; readonly found: string };
declare const lexerBrand: unique symbol;
// P5: K is invariant so Lexer<"num"> cannot widen to Lexer<"num" | "bogus"> and pass unknown tokens.
interface Lexer<in out K extends string> extends Inert {
  readonly [lexerBrand]: (kind: K) => K;
  readonly tokens: (text: string) => Result<List<Lexeme<K>>, ParseError>;
}

// ---- grammars over a lexer's tokens ----
// Each has one reading of every input, which one token of lookahead decides: the compiler
// refuses choices that start alike, sequences whose split is unclear, repetitions of what can
// be empty and left recursion (docs/parsing.md). So a parser never goes back.
//   const value: Grammar<Int> = recursive((value) => choice(
//     L.token("number").map((t) => t.text.parseInt().orElse(0)),
//     enclosed(L.token("open"), value, L.token("close"))));
declare const grammarBrand: unique symbol;
interface Grammar<out A> extends Inert {
  readonly [grammarBrand]: () => A;
  map<B>(f: (value: A) => B): Grammar<B>;
  then<B, C>(next: Grammar<B>, join: (first: A, second: B) => C): Grammar<C>;
  parse(text: string): Result<A, ParseError>;
}
interface Lexer<in out K extends string> {
  token(kind: K): Grammar<Lexeme<K>>;
}
declare function always<A>(value: A): Grammar<A>; // reads nothing
declare function choice<A>(first: Grammar<A>, second: Grammar<NoInfer<A>>, ...more: Grammar<NoInfer<A>>[]): Grammar<A>;
declare function optional<A>(item: Grammar<A>): Grammar<Option<A>>;
declare function many<A>(item: Grammar<A>): Grammar<List<A>>;
declare function many1<A>(item: Grammar<A>): Grammar<List<A>>; // at least one
declare function sepBy<A, B>(item: Grammar<A>, separator: Grammar<B>): Grammar<List<A>>;
declare function sepBy1<A, B>(item: Grammar<A>, separator: Grammar<B>): Grammar<List<A>>;
declare function enclosed<O, A, C>(open: Grammar<O>, inner: Grammar<A>, close: Grammar<C>): Grammar<A>;
declare function chainLeft<A>(item: Grammar<A>, operator: Grammar<(left: A, right: A) => A>): Grammar<A>;
declare function recursive<A>(body: (self: Grammar<A>) => Grammar<A>): Grammar<A>;

// ======== routes.d.ts ========

// Routes whose parameters are read off the pattern: a handler cannot ask for one that is
// not there, and every `:name` is a string by the time it runs.
type PathNames<P extends string> =
  P extends `${string}:${infer N}/${infer Rest}` ? N | PathNames<`/${Rest}`>
  : P extends `${string}:${infer N}` ? N : never;
type PathParams<P extends string> = { readonly [K in PathNames<P>]: string };
declare const routeBrand: unique symbol;
interface HttpRoute<F extends Effect> extends Inert { readonly [routeBrand]: () => F }
type HttpMethod = "GET" | "POST";
declare function route<P extends string, F extends Effect>(
  method: HttpMethod, pattern: P & LiteralText<P>, handle: (params: PathParams<P>, request: Request) => IO<Response, never, F>,
): HttpRoute<F>;
type RouteEffects<R> = R extends HttpRoute<infer F> ? F : never;
// The first route whose method and pattern fit; 404 if none does.
declare function router<R extends HttpRoute<Effect>>(...routes: R[]): (request: Request) => IO<Response, never, RouteEffects<R>>;

// ======== secret.d.ts ========

// A secret cannot be printed, concatenated, compared with `===`, sent over a channel as
// text or written out: the only way to the value is `reveal`, which names its reason.
// Imported by name: `import { ... } from "std/secrets"`.
declare module "std/secrets" {
  const secretBrand: unique symbol;
  interface Secret<T> {
    readonly [secretBrand]: () => T;
    reveal<R extends string>(why: R & LiteralText<R>): T;
    readonly matches: (guess: T) => boolean; // takes the same time wherever the guess differs
    map<U>(f: (value: T) => U): Secret<U>; // still secret
  }
  function secret<T extends string>(value: T): Secret<string>;
  // A derived schema reads a `Secret<string>` field and writes it as "[secret]".
}

// ======== socket.d.ts ========

// TCP. A socket exists only inside the function it is handed to, which closes it.
type SocketError =
  | { readonly tag: "refused" }
  | { readonly tag: "closed" }
  | { readonly tag: "timedOut" }
  | { readonly tag: "tooLong" }
  | { readonly tag: "failed"; readonly reason: string };
declare const socketBrand: unique symbol;
interface Socket {
  readonly [socketBrand]: true;
  read(atMost: Positive): IO<Bytes, SocketError, "net">; // at least one byte
  readExactly(count: Natural): IO<Bytes, SocketError, "net">;
  readUntil(delimiter: Bytes, limit: Positive): IO<Bytes, SocketError, "net">; // delimiter included
  write(data: Bytes): IO<Unit, SocketError, "net">;
  timeoutAfter(millis: Positive): IO<Unit, never, "net">; // for every read and write from now
}
declare function connecting<A, E, F extends Effect>(
  host: string & NoInfer<Confined<A, E>>, port: Refined<Int, "Port">, use: (socket: Socket) => IO<A, E, F>,
): IO<A, E | SocketError, F | "net">;
// Listens to this machine alone, or to the address in `LANG_LISTEN`. Each connection has its own task; one that fails ends alone.
declare function listening<F extends Effect>(
  port: Refined<Int, "Port">, handle: (socket: Socket) => IO<Unit, SocketError, F>,
): IO<never, SocketError, F | "net">;
// The same on a free port, for exactly as long as `use` runs.
declare function withListener<A, E, F extends Effect, G extends Effect>(
  handle: ((socket: Socket) => IO<Unit, SocketError, F>) & NoInfer<Confined<A, E>>,
  use: (port: Refined<Int, "Port">) => IO<A, E, G>,
): IO<A, E | SocketError, F | G | "net">;

// ======== sql.d.ts ========

// SQL checked while type-checking: SELECT cols|* FROM table [WHERE col =|<|> literal|? [AND ...]]
// Imported by name: `import { ... } from "std/sql"`.
declare module "std/sql" {
  type SqlTrim<S extends string> = S extends ` ${infer R}` ? SqlTrim<R> : S extends `${infer R} ` ? SqlTrim<R> : S;
  type SqlComma<S extends string, A extends string[] = []> =
    S extends `${infer H},${infer T}` ? SqlComma<T, [...A, SqlTrim<H>]> : [...A, SqlTrim<S>];
  type SqlAnd<S extends string, A extends string[] = []> =
    S extends `${infer H} AND ${infer T}` ? SqlAnd<T, [...A, SqlTrim<H>]> : [...A, SqlTrim<S>];
  type SqlParse<Q extends string> =
    SqlTrim<Q> extends `SELECT ${infer C} FROM ${infer Rest}`
      ? SqlTrim<Rest> extends `${infer T} WHERE ${infer W}`
        ? { cols: SqlComma<C>; table: SqlTrim<T>; where: SqlAnd<W> }
        : { cols: SqlComma<C>; table: SqlTrim<Rest>; where: [] }
      : never;
  interface SqlError<M extends string> { readonly sqlError: M }
  type SqlLiteral<V extends string> =
    V extends `'${string}'` ? string : V extends `${number}` ? Int : V extends "true" | "false" ? boolean : never;
  type SqlCheckCond<C extends string, Row> =
    C extends `${infer Col} ${infer Op} ${infer V}`
      ? Op extends "=" | "<" | ">"
        ? Col extends keyof Row
          ? V extends "?" ? never
            : [SqlLiteral<V>] extends [never] ? `bad value ${V}`
            : SqlLiteral<V> extends Row[Col] ? never : `type mismatch: ${C}`
          : `unknown column ${Col}`
        : `unknown operator ${Op}`
      : `bad condition: ${C}`;
  type SqlCheckConds<W extends string[], Row> = { [K in keyof W]: SqlCheckCond<W[K] & string, Row> }[number];
  type SqlCheckCols<C extends string[], Row> =
    C extends ["*"] ? never : Exclude<C[number], keyof Row> extends infer U extends string ? `unknown column ${U}` : never;
  type SqlErrors<Q extends string, DB> =
    [SqlParse<Q>] extends [never] ? "expected SELECT ... FROM ..."
    : SqlParse<Q> extends { cols: infer C extends string[]; table: infer T extends string; where: infer W extends string[] }
      ? T extends keyof DB ? SqlCheckCols<C, DB[T]> | SqlCheckConds<W, DB[T]> : `unknown table ${T}`
      : never;
  type SqlValid<Q extends string, DB> =
    string extends Q ? SqlError<"the query must be a literal">
    : [LiteralSeveral<Q>] extends [false] ? ([SqlErrors<Q, DB>] extends [never] ? unknown : SqlError<SqlErrors<Q, DB>>)
    : SqlError<"one query literal is required, not a choice of several">;
  type QueryRow<Q extends string, DB> =
    SqlParse<Q> extends { cols: infer C extends string[]; table: infer T extends keyof DB }
      ? C extends ["*"] ? DB[T] : Pick<DB[T], C[number] & keyof DB[T]>
      : never;
  type SqlParamsOf<W extends string[], R, A extends unknown[] = []> =
    W extends [infer H extends string, ...infer T extends string[]]
      ? H extends `${infer Col} ${string} ?` ? SqlParamsOf<T, R, [...A, R[Col & keyof R]]> : SqlParamsOf<T, R, A>
      : A;
  type QueryParams<Q extends string, DB> =
    SqlParse<Q> extends { table: infer T extends keyof DB; where: infer W extends string[] } ? SqlParamsOf<W, DB[T]> : [];

  type DbError = { readonly tag: "database"; readonly reason: string };
  interface Database<DB> extends Inert {
    query<Q extends string>(sql: Q & SqlValid<Q, DB>, ...params: QueryParams<Q, DB>): IO<List<QueryRow<Q, DB>>, DbError, "fs">;
  }
  // A file holding tables as JSON: {"table": [{...}, ...]}.
  function database<DB>(path: string): Database<DB>;
}

// ======== stream.d.ts ========

// Lazy sequences: nothing is computed until it is asked for. Whether a stream can be endless
// is part of its type, so reading all of one that never ends does not compile.
//   iterate(1, (n) => n.add(n)).take(10).toList()
type Extent = "finite" | "endless";
type Shorter<A extends Extent, B extends Extent> = [A] extends ["finite"] ? "finite" : [B] extends ["finite"] ? "finite" : "endless";
type Ends<L extends Extent> = [L] extends ["finite"] ? unknown : CompileError<"this stream may never end: `take` a number of items first">;
type Patience<L extends Extent> = [L] extends ["finite"] ? [] : [rejections: Positive];
declare const streamBrand: unique symbol;
interface Stream<T, out L extends Extent> {
  readonly [streamBrand]: () => [T, L];
  map<U>(f: (item: T) => U): Stream<U, L>;
  // Looking for the next item of an endless stream may never succeed, so there the filter says
  // how many in a row it may reject before it traps. A finite stream needs no such number.
  filter(keep: (item: T) => boolean, ...patience: Patience<L>): Stream<T, L>;
  take(count: Int): Stream<T, "finite">;
  takeWhile(keep: (item: T) => boolean): Stream<T, L>; // might never stop, so no promise
  drop(count: Int): Stream<T, L>;
  scan<A>(start: A, step: (total: A, item: T) => A): Stream<A, L>; // every running total
  zip<U, M extends Extent>(other: Stream<U, M>): Stream<{ readonly first: T; readonly second: U }, Shorter<L, M>>;
  append(this: Stream<T, L> & Ends<L>, other: Stream<T, L>): Stream<T, L>;
  fold<A>(this: Stream<T, L> & Ends<L>, start: A, step: (total: A, item: T) => A): A;
  find(this: Stream<T, L> & Ends<L>, wanted: (item: T) => boolean): Option<T>;
  toList(this: Stream<T, L> & Ends<L>): List<T>;
}
declare function stream<T>(items: List<T>): Stream<T, "finite">;
declare function countFrom(first: Int): Stream<Int, "endless">;
declare function iterate<T>(seed: T, next: (item: T) => T): Stream<T, "endless">;
declare function unfold<S, T>(seed: S, step: (state: S) => Option<{ readonly item: T; readonly next: S }>): Stream<T, "endless">;

// ======== testing.d.ts ========

// Tests. `langc test file.ts` runs every exported `TestCase` of the file, in the order written,
// and says which failed and why. A trap inside a test fails that test and no other.
declare module "std/testing" {
  const testBrand: unique symbol;
  interface TestCase {
    readonly [testBrand]: "test";
  }
  interface Verdict {
    readonly [testBrand]: "verdict";
  }
  function test(name: string, check: () => Verdict): TestCase;
  // where finding out takes doing something: reading a file, asking a server
  // an error fails it; it is given no services, so it provides what it uses, as `main` does
  function testing<E, F extends BuiltinEffect>(name: string, work: IO<Verdict, E, F>): TestCase;
  // a list known to have items is compared with any list
  type Plain<T> = T extends NonEmptyList<infer Item> ? List<Item> : T;
  // equal as `===` is, and said with both values where they are not
  function expect<T>(
    actual: T, expected: NoInfer<Plain<T>> & ([T] extends [Bytes] ? unknown
      : [Opaque<T>] extends [never] ? unknown : CompileError<"these cannot be compared: a value that may hold a function has no equality">),
  ): Verdict;
  function truth(condition: boolean): Verdict;
  function every(...verdicts: Verdict[]): Verdict; // all of them, or the first that fails
}

// ======== time.d.ts ========

// Time. An Instant is a point; a Duration is a length. Two instants cannot be added, and a
// duration is not a number of anything until it is asked for one.
// Imported by name: `import { ... } from "std/time"`.
declare module "std/time" {
  interface Instant extends Inert {
    plus(length: Duration): Instant;
    minus(length: Duration): Instant;
    since(earlier: Instant): Duration;
    isBefore(other: Instant): boolean;
    equals(other: Instant): boolean;
    epochMillis(): Int;
    iso(): string; // 2026-12-27T13:05:09.25Z: no trailing zeros in the fraction
    at(zone: Zone): DateTime; // what a clock there shows
  }
  interface Duration extends Inert {
    plus(other: Duration): Duration;
    minus(other: Duration): Duration;
    times(count: Int): Duration;
    isLongerThan(other: Duration): boolean;
    millis(): Int;
    seconds(): Int;
    readonly [showableBrand]: true;
    show(): string;
  }
  interface Zone extends Inert { name(): string }
  type Weekday = "monday" | "tuesday" | "wednesday" | "thursday" | "friday" | "saturday" | "sunday";
  // An instant seen in a zone.
  interface DateTime extends Inert {
    year(): Int; month(): Int; day(): Int;
    hour(): Int; minute(): Int; second(): Int;
    weekday(): Weekday;
    date(): CivilDate;
    clock(): string; // 13:05:09
    iso(): string; // with its offset
    offsetMinutes(): Int;
    instant(): Instant;
  }
  // A day of the calendar, with no time and no zone. There is no 30th of February.
  interface CivilDate extends Inert {
    year(): Int; month(): Int; day(): Int;
    weekday(): Weekday;
    plusDays(count: Int): CivilDate;
    plusMonths(count: Int): CivilDate; // the 31st becomes the last day of a shorter month
    daysUntil(later: CivilDate): Int;
    isBefore(other: CivilDate): boolean;
    equals(other: CivilDate): boolean;
    iso(): string; // 2026-12-27
    startIn(zone: Zone): Instant;
  }
  const utc: Zone;
  function zoneNamed(name: string): Option<Zone>; // "Asia/Kolkata"
  function currentTime(): IO<Instant, never, "clock">;
  function instantAt(epochMillis: Int): Instant;
  function parseInstant(text: string): Option<Instant>; // RFC 3339
  function dateOf(year: Int, month: Int, day: Int): Option<CivilDate>;
  function parseDate(text: string): Option<CivilDate>;
  function today(zone: Zone): IO<CivilDate, never, "clock">;
  function millisOf(count: Int): Duration;
  function secondsOf(count: Int): Duration;
  function minutesOf(count: Int): Duration;
  function hoursOf(count: Int): Duration;
}

// ======== types.d.ts ========

// New types from old ones, and abstractions over types.

// ---- checked types: a value of one has passed its check. ----
declare const refinedBrand: unique symbol;
interface Refined<Base, Name extends string> {
  readonly [refinedBrand]: (name: Name) => Name;
  unwrap(): Base;
}
interface Refinement<Base, Name extends string> extends Inert { readonly parse: (value: Base) => Option<Refined<Base, Name>> }
// `newtype<Int, "Even">("Even", (n) => n % 2 === 0)` makes them; `schema<T>()` runs the check
// on what it reads. [transpiler] each Name is defined exactly once, so a weaker check cannot
// forge it.
declare function newtype<Base, Name extends string>(name: Name, holds: (value: Base) => boolean): Refinement<Base, Name>;

// ---- abstract types, as ML seals them ----
// A module exports the type and the functions that make and read it, and keeps the `newtype`
// to itself: outside, nothing else can build one or look inside. Nothing exists at run time.
//   export type UserId = Abstract<string, "UserId">;
//   const id = newtype<string, "UserId">("UserId");               // not exported
//   export const userId = (text: string): Option<UserId> => ...id.wrap(text)...
declare const abstractBrand: unique symbol;
interface Abstract<Repr, Name extends string> { readonly [abstractBrand]: (name: Name, repr: Repr) => [Name, Repr] }
interface Newtype<Repr, Name extends string> extends Inert {
  readonly wrap: (value: Repr) => Abstract<Repr, Name>;
  readonly unwrap: (value: Abstract<Repr, Name>) => Repr;
  readonly order: (of: Ord<Repr>) => Ord<Abstract<Repr, Name>>;
}
// [transpiler] each Name is defined exactly once, so another module cannot forge the type.
declare function newtype<Repr, Name extends string>(name: Name): Newtype<Repr, Name>;

// ---- type classes, as explicit dictionaries ----
// A member that takes a T is written as a function property, never as a method: tsc checks
// method parameters loosely, which would let an Ord<Int> pass as an Ord<Int | string>.
type Ordering = { readonly tag: "less" } | { readonly tag: "equal" } | { readonly tag: "greater" };
interface Eq<T> { readonly equals: (a: T, b: T) => boolean }
interface Ord<T> extends Eq<T> { readonly compare: (a: T, b: T) => Ordering }
interface Show<T> { readonly show: (value: T) => string }
declare const intOrd: Ord<Int>;
declare const textOrd: Ord<string>;
// [transpiler] generates these from the structure of T; T may not contain functions.
declare function derive<T>(
  ...unable: [Opaque<T>] extends [never] ? [] : [CompileError<"`derive` needs a type made of data only, without functions">]
): Ord<T> & Show<T>;

// What `===` means between records, lists, options and the like: equal all the way down.
// The compiler reads `a === b` so where neither side is text, a float or a boolean.
// Operands of a type parameter bounded by flat values: the form below decides by a condition on
// T, which `tsc` cannot while T is open.
type FlatValue__ = string | number | boolean | { [S in Size]: Integer<S> }[Size];
declare function __flat<T extends FlatValue__>(one: T, other: T): boolean;
declare function __same<T>(
  // T is read from both sides, so a constant the checker knows to be one case still compares with
	// a value of the whole union; two unrelated types are refused as before.
	// `[T]`, not `T`: over a union the condition would be asked of each case, and one that is data,
  // such as `none`, would let in the case that holds a secret
  one: T, other: T & ([T] extends [Bytes] ? unknown // compared byte by byte
    : [Opaque<T>] extends [never] ? unknown : CompileError<"these cannot be compared: a value that may hold a function has no equality; bound the type parameter, or take an `Eq<T>`">),
): boolean;
// The second form reads T from the right side, for a left side that `tsc` knows to be one case of
// it: `const e: E = { tag: "lit" }` compared with a value of `E`.
declare function __same<T>(
  one: NoInfer<T>, other: T & ([T] extends [Bytes] ? unknown
    : [Opaque<T>] extends [never] ? unknown : CompileError<"these cannot be compared: a value that may hold a function has no equality; bound the type parameter, or take an `Eq<T>`">),
): boolean;


// ---- higher-kinded types, as a type-level function ----
// `Apply` says case by case what the library's kinds give. A program's own kind says what it gives
// with `this["arg"]`, and `Apply` marks it with a function of A to A: without that mark `tsc`
// would take `Apply<F, Int>` for any other argument inside a generic function.
type KindName = "option" | "list" | "id" | "const" | "own";
declare const atKind: unique symbol;
// `interface StateKind extends OwnKind { readonly out: State<this["arg"]> }`
interface OwnKind extends Kind { readonly is: "own"; readonly arg: unknown; readonly out: unknown }
interface Kind { readonly is: KindName }
// A literal stands for its type in the mark: in a generic function `pure(1)` gives an
// `Apply<F, number>`. What is known of a marked number (`NonZero`) stays.
type Keyed<K extends string | number> = { readonly [P in K]: 1 };
type Marked<A> =
  A extends boolean ? boolean
  : A extends string ? ({} extends Keyed<A> ? A : string)
  : A extends number ? ({} extends Keyed<A> ? A : number)
  : A;
type Apply<F extends Kind, A> =
  F extends { readonly is: "option" } ? Option<A>
  : F extends { readonly is: "list" } ? List<A>
  : F extends { readonly is: "id" } ? A
  : F extends { readonly is: "const"; readonly holds: infer X } ? X
  : F extends OwnKind ? (F & { readonly arg: A })["out"] & { readonly [atKind]?: (a: Marked<A>) => Marked<A> }
  : never;
interface OptionKind extends Kind { readonly is: "option" }
interface ListKind extends Kind { readonly is: "list" }
// The two that give what a GADT gives: an expression written against a signature over F is
// evaluated where F is `IdKind` (an integer expression is an integer) and printed where F is
// `ConstKind<string>` (every expression is text), and an ill-typed one is neither.
interface IdKind extends Kind { readonly is: "id" }
interface ConstKind<X> extends Kind { readonly is: "const"; readonly holds: X }
// `kind` is never there: it is what lets `tsc` read F off a dictionary handed to a generic
interface Functor<F extends Kind> { readonly kind?: F; map<A, B>(value: Apply<F, A>, f: (a: A) => B): Apply<F, B> }
interface Monad<F extends Kind> extends Functor<F> {
  pure<A>(value: A): Apply<F, A>;
  andThen<A, B>(value: Apply<F, A>, f: (a: A) => Apply<F, B>): Apply<F, B>;
}
declare const optionMonad: Monad<OptionKind>;
declare const listMonad: Monad<ListKind>;

// `Do(monad, function* (bind) { const x = yield* bind(value); ... })` for any monad. The brand
// keeps the other kinds of step out.
declare const stepOf: unique symbol;
type MonadStep<F extends Kind> = { readonly [stepOf]: F };
declare function Do<F extends Kind, A>(
  monad: Monad<F>,
  body: (bind: <X>(value: Apply<F, X>) => Generator<MonadStep<F>, NoInfer<X>, unknown>) => Generator<MonadStep<F>, A | (A & []), unknown>, // `& []`: a tuple is read as one
): Apply<F, A>;

// ---- a value used exactly once: a token, a one-time key, a reply that must be sent ----
declare const onceBrand: unique symbol;
interface Once<T> {
  readonly [onceBrand]: (value: T) => T;
  take(): T;
}
declare function once<T>(value: T): Once<T>; // [transpiler] one use on every path; never stored

// ---- a function that promises to finish. [transpiler] checked: something gets smaller ----
type Total<R> = R;

type LiteralText<S extends string> =
  string extends S ? CompileError<"write the text itself here, in quotes and not from a variable, as in `quantity(\"m\", 1.5)` or `reveal(\"to sign\")`"> : LiteralOne<S>;

// ======== units.d.ts ========

// Units of measure as a dimension algebra: a unit is a map from base unit to exponent, so
// metres per second times seconds is metres, and it does not matter in which order.
// Imported by name: `import { ... } from "std/units"`.
declare module "std/units" {
  const unitBrand: unique symbol;
  interface Quantity<in out D extends object> extends Inert {
    readonly [unitBrand]: (unit: D) => D;
    add(other: Quantity<D>): Quantity<D>;
    sub(other: Quantity<D>): Quantity<D>;
    scale(factor: number): Quantity<D>;
    times<E extends object>(other: Quantity<E>): Quantity<UnitTimes<D, E>>;
    per<E extends object>(other: Quantity<E>): Quantity<UnitTimes<D, UnitInverse<E>>>;
    lt(other: Quantity<D>): boolean;
    value(): number;
  }
  function quantity<U extends string>(unit: U & LiteralText<U>, value: number): Quantity<{ readonly [K in U]: 1 }>;
  // A quantity without a dimension is a plain number again.
  function ratio(value: Quantity<{}>): number;


  // Small signed integers, built from tuples.
  type DimTally<N extends number, T extends 0[] = []> = T["length"] extends N ? T : DimTally<N, [...T, 0]>;
  type DimNegative<N extends number> = `${N}` extends `-${string}` ? true : false;
  type DimMagnitude<N extends number> = `${N}` extends `-${infer P extends number}` ? P : N;
  type DimNegate<N extends number> = N extends 0 ? 0
    : `${N}` extends `-${infer P extends number}` ? P
    : `-${N}` extends `${infer M extends number}` ? M : never;
  type DimDifference<P extends number, N extends number> =
    DimTally<P> extends [...DimTally<N>, ...infer R] ? R["length"] & number
    : DimTally<N> extends [...DimTally<P>, ...infer R] ? DimNegate<R["length"] & number> : never;
  type DimSum<A extends number, B extends number> =
    DimNegative<A> extends true
      ? DimNegative<B> extends true ? DimNegate<[...DimTally<DimMagnitude<A>>, ...DimTally<DimMagnitude<B>>]["length"] & number> : DimDifference<B, DimMagnitude<A>>
      : DimNegative<B> extends true ? DimDifference<A, DimMagnitude<B>> : [...DimTally<A>, ...DimTally<B>]["length"] & number;

  type DimPower<D, K> = K extends keyof D ? D[K] & number : 0;
  type UnitTimes<A, B> = {
    readonly [K in keyof A | keyof B as DimSum<DimPower<A, K>, DimPower<B, K>> extends 0 ? never : K]: DimSum<DimPower<A, K>, DimPower<B, K>>;
  };
  type UnitInverse<D> = { readonly [K in keyof D]: DimNegate<D[K] & number> };
}

// ======== editor/forms.d.ts ========

// Two forms the compiler rewrites before its checker sees them, typed for plain `tsc`.
//
// `Do(function* () { ... })`: what the block is, and what it can fail with and uses, `tsc` reads
// from its steps.
// The mistakes the compiler reports are types here, so that an editor shows them where the block is used.
type DoMark = DoIO<unknown, Effect> | DoFail<unknown> | DoAbsent | DoSTM;
type Block<Y, A> = [Y] extends [never] ? any
  : [Exclude<Y, DoMark>] extends [never] ? BlockOf<Y, A>
  : CompileError<"a step is written `yield* e`, with the star">;
type BlockOf<Y, A> = [Extract<Y, DoSTM>] extends [never]
  ? [Extract<Y, DoAbsent>] extends [never]
    ? [Y] extends [DoFail<unknown>] ? Result<A, DoErrors<Y>> & IO<A, DoErrors<Y>, never> // an `IO` where one is expected
    : IO<A, DoErrors<Y>, DoEffects<Y>>
    : [Y] extends [DoAbsent] ? Option<A>
    : CompileError<"a step that may be absent stands only among its own kind; turn the `Option` into a `Result` or `match` it">
  // P9: STM blocks only accept DoSTM steps (never Result/DoFail, which would drop the error type).
  : [Exclude<Y, DoSTM>] extends [never] ? STM<A>
  : CompileError<"an effect cannot run inside a transaction, which may be retried">;
// Overloads, not a test of the result type, say a block has no `return`: a test would not be
// settled inside a generic function. A block that only fails gives `never`, and comes first.
declare function Do<Y>(body: () => Generator<Y, never, unknown>): Block<Y, never>;
declare function Do<Y>(body: () => Generator<Y, void, unknown>): CompileError<"a `Do` block ends with `return`">;
declare function Do<Y, A>(body: () => Generator<Y, A, unknown>): Block<Y, A>;

// `match` with a `_` arm (P9: also refuse non-literal `string` tag unions).
declare function match<U extends { readonly tag: string }, A extends SomeArms<U, ArmValue>>(
  value: U, arms: A & { readonly [K in Exclude<keyof A, U["tag"] | "_">]: CompileError<"there is no such case"> }
    & (string extends U["tag"] ? CompileError<"`match` needs a union whose `tag` values are literals"> : unknown),
): ResultOf<A>;

interface Promise<T> {}

// A cell started with one bare literal holds any value of that kind, not only that one.
type Widened<T> = [LiteralSeveral<T>] extends [false]
  ? T extends string ? (string extends T ? T : keyof T extends keyof string ? string : T)
  : T extends number ? (number extends T ? T : keyof T extends keyof number ? number : T)
  : T extends boolean ? boolean : T
  : T;
declare function ref<T>(initial: T & NoInfer<PlainData<T>>): STM<Ref<Widened<T>>>;

// ======== editor/integers.d.ts ========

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

// ======== editor/regex.d.ts ========

// A regular expression read by `tsc` itself, one character at a time: what is wrong with it is an
// error in the editor, and its named groups are fields with their types. Where this reading cannot
// be sure what the compiler will make of a group, the field is left untyped rather than guessed.

// one named group, as text `name:number:optional`: a text is not worked out again at each step,
// which an object would be, and the steps would run out
type RxGroup = `${string}:${"yes" | "no" | "unsure"}:${"always" | "maybe"}`;
type RxName<G extends RxGroup> = G extends `${infer N}:${string}` ? N : never;
// one open group: name, whether its text is digits so far, whether it holds `|`, whether this
// branch and the branches before it can match nothing, and the named groups read inside it
type RxFrame = [name: string, digits: RxDigits, alt: boolean, branch: boolean, before: boolean, groups: RxGroup];
type RxDigits = "none" | "yes" | "no" | "unsure";
type RxTop = [name: "", digits: "none", alt: false, branch: true, before: false, groups: never];
type RxFail<M extends string> = { error: M };

type RxDigit = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9";
type RxIsCount<S extends string, Seen = false> = S extends "" ? Seen
  : S extends `${infer H}${infer T}` ? (H extends RxDigit ? RxIsCount<T, true> : false) : false;
type RxOr<A extends boolean, B extends boolean> = [A, B] extends [false, false] ? false : true;
type RxAnd<A extends boolean, B extends boolean> = [A, B] extends [true, true] ? true : false;
type RxJoin<A extends RxDigits, B extends RxDigits> =
  A extends "no" ? "no" : B extends "no" ? "no" : A extends "unsure" ? "unsure" : B extends "unsure" ? "unsure" : "yes";

// `{n}`, `{n,}` and `{n,m}` as [may be none, may be many]; other braces are ordinary text
type RxCount<C extends string> =
  C extends `${infer A},${infer B}`
    ? RxIsCount<A> extends true
      ? B extends "" ? [A extends "0" ? true : false, true]
        : RxIsCount<B> extends true ? [A extends "0" ? true : false, B extends "0" | "1" ? false : true] : never
      : never
    : RxIsCount<C> extends true ? [C extends "0" ? true : false, C extends "0" | "1" ? false : true] : never;
// the repetition that starts `S`: [may be none, may be many, what follows, written lazy]
type RxQuant<S extends string> =
  S extends `*${infer R}` ? RxLazy<true, true, R>
  : S extends `+${infer R}` ? RxLazy<false, true, R>
  : S extends `?${infer R}` ? RxLazy<true, false, R>
  : S extends `{${infer C}}${infer R}`
    ? [RxCount<C>] extends [never] ? [false, false, S, false]
      : RxCount<C> extends [infer Z extends boolean, infer M extends boolean] ? RxLazy<Z, M, R> : [false, false, S, false]
    : [false, false, S, false];
type RxLazy<Z extends boolean, M extends boolean, R extends string> =
  R extends `?${infer T}` ? [Z, M, T, true] : [Z, M, R, false];

// what is inside `[...]`, and what follows it
type RxClass<S extends string, Body extends string = "", Start extends boolean = true> =
  S extends `\\${infer C}${infer R}` ? RxClass<R, `${Body}\\${C}`, false>
  : S extends `^${infer R}` ? RxClass<R, `${Body}^`, Body extends "" ? true : false>
  : S extends `]${infer R}` ? (Start extends true ? RxClass<R, `${Body}]`, false> : [Body, R])
  : S extends `[:${infer N}:]${infer R}` ? RxClass<R, `${Body}[:${N}:]`, false>
  : S extends `${infer C}${infer R}` ? RxClass<R, `${Body}${C}`, false>
  : never;
type RxOnlyDigits<S extends string> = S extends "" ? true
  : S extends `\\d${infer T}` ? RxOnlyDigits<T>
  : S extends `${infer H}${infer T}` ? (H extends RxDigit | "-" ? RxOnlyDigits<T> : false) : false;
type RxClassDigits<B extends string> = B extends "0-9" | "\\d" ? "yes" : RxOnlyDigits<B> extends true ? "unsure" : "no";

type RxOptional<G extends RxGroup> = G extends `${infer N}:${infer K extends "yes" | "no" | "unsure"}:${string}` ? `${N}:${K}:maybe` : never;

// One step of the reading: `Stack` holds the groups around `Top`; `Seen` collects "anchor" and
// "lazy". It gives the next state, or the end.
type RxStep<S extends string, Stack extends RxFrame[], Top extends RxFrame, Seen extends string> =
  S extends "" ? Stack extends []
    ? { groups: Top[2] extends true ? RxOptional<Top[5]> : Top[5]; empty: RxOr<Top[3], Top[4]>; seen: Seen }
    : RxFail<"missing )">
  : S extends `\\Q${infer R}`
    ? R extends `${infer Q}\\E${infer T}`
      ? ["go", T, Stack, [Top[0], "no", Top[2], Q extends "" ? Top[3] : false, Top[4], Top[5]], Seen]
      : RxFail<"`\\Q` quotes up to `\\E`, which is missing">
  : S extends `\\${infer C}${infer R}`
    ? C extends Exclude<RxDigit, "0"> ? RxFail<"there are no back references: a match takes time linear in the text">
      : C extends "b" | "B" | "A" | "z" ? RxAtom<R, "no", true, Stack, Top, Seen | "anchor">
      : RxAtom<R, C extends "d" ? "yes" : "no", false, Stack, Top, Seen>
  : S extends `[${infer R}`
    ? [RxClass<R>] extends [never] ? RxFail<"missing closing ]">
      : RxClass<R> extends [infer B extends string, infer T extends string]
        ? RxAtom<T, RxClassDigits<B>, false, Stack, Top, Seen>
        : RxFail<"missing closing ]">
  : S extends `(?=${string}` | `(?!${string}` | `(?<=${string}` | `(?<!${string}`
    ? RxFail<"there is no look-ahead or look-behind: a match takes time linear in the text">
  : S extends `(?<${infer N}>${infer R}` ? ["go", R, [...Stack, Top], [N, "none", false, true, false, never], Seen]
  : S extends `(?P<${infer N}>${infer R}` ? ["go", R, [...Stack, Top], [N, "none", false, true, false, never], Seen]
  : S extends `(?:${infer R}` ? ["go", R, [...Stack, Top], ["", "none", false, true, false, never], Seen]
  : S extends `(?i)${infer R}` | `(?s)${infer R}` | `(?m)${infer R}` | `(?U)${infer R}` ? ["go", R, Stack, Top, Seen]
  : S extends `(?i:${infer R}` | `(?s:${infer R}` | `(?m:${infer R}` | `(?U:${infer R}`
    ? ["go", R, [...Stack, Top], ["", "none", false, true, false, never], Seen]
  : S extends `(${infer R}` ? ["go", R, [...Stack, Top], ["", "none", false, true, false, never], Seen]
  : S extends `)${infer R}` ? RxClose<R, Stack, Top, Seen>
  : S extends `|${infer R}` ? ["go", R, Stack, [Top[0], Top[1] extends "no" ? "no" : "unsure", true, true, RxOr<Top[3], Top[4]>, Top[5]], Seen]
  : S extends `^${infer R}` | `$${infer R}` ? RxAtom<R, "no", true, Stack, Top, Seen | "anchor">
  : S extends `*${string}` | `+${string}` | `?${string}` ? RxFail<"there is nothing here to repeat">
  : S extends `${string}${infer R}` ? RxAtom<R, "no", false, Stack, Top, Seen>
  : RxFail<"a regular expression is written as a literal">;

// one atom read, then its repetition
type RxAtom<R extends string, D extends RxDigits, Empty extends boolean, Stack extends RxFrame[], Top extends RxFrame, Seen extends string> =
  RxQuant<R> extends [infer Z extends boolean, infer _M, infer Rest extends string, infer Lazy extends boolean]
    ? ["go", Rest, Stack,
        [Top[0], RxJoin<Top[1], Z extends true ? "no" : D>, Top[2], RxAnd<Top[3], RxOr<Empty, Z>>, Top[4], Top[5]],
        Seen | (Lazy extends true ? "lazy" : never)]
    : never;

// a `)`: the group's names, what its repetition does to them, and what it adds to the group around
type RxClose<R extends string, Stack extends RxFrame[], Top extends RxFrame, Seen extends string> =
  Stack extends [...infer Below extends RxFrame[], infer P extends RxFrame]
    ? RxQuant<R> extends [infer Z extends boolean, infer M extends boolean, infer Rest extends string, infer Lazy extends boolean]
      ? ((Top[2] extends true ? RxOptional<Top[5]> : Top[5])
          | (Top[0] extends "" ? never : `${Top[0]}:${Top[1] extends "none" ? "no" : Top[1] & ("yes" | "no" | "unsure")}:always`)
        ) extends infer All extends RxGroup
        ? [M, [All] extends [never] ? false : true] extends [true, true]
          ? RxFail<`the group \`${RxName<All>}\` is inside a repetition, which would keep only its last turn`>
          : [Extract<RxName<P[5]>, RxName<All>>] extends [never]
            ? ["go", Rest, Below,
                [P[0], RxJoin<P[1], Top[1] extends "no" ? "no" : "unsure">, P[2], RxAnd<P[3], RxOr<RxOr<Top[3], Top[4]>, Z>>, P[4],
                  P[5] | (Z extends true ? RxOptional<All> : All)],
                Seen | (Lazy extends true ? "lazy" : never)]
            : RxFail<`two groups are named \`${RxName<All>}\``>
        : never
      : never
    : RxFail<"unexpected )">;

// The loop, and nothing else: a tail call, which `tsc` follows about a thousand times.
type RxRun<State> =
  State extends ["go", infer S extends string, infer Stack extends RxFrame[], infer Top extends RxFrame, infer Seen extends string]
    ? RxRun<RxStep<S, Stack, Top, Seen>>
    : State;
type RxRead<S extends string> = RxRun<["go", S, [], RxTop, never]>;

// `tsc` follows the loop about a thousand times. A longer pattern is left to the compiler, rather
// than refused here: sixteen characters a step, sixty steps.
type RxLong<S extends string, Steps extends 0[] = []> =
  Steps["length"] extends 60 ? true
  : S extends `${infer _a}${infer _b}${infer _c}${infer _d}${infer _e}${infer _f}${infer _g}${infer _h}${infer _i}${infer _j}${infer _k}${infer _l}${infer _m}${infer _n}${infer _o}${infer _p}${infer R}`
    ? RxLong<R, [...Steps, 0]> : false;

// the fields a match has: a group of digits is an `Int`, one that may take no part an `Option`
type RxValue<D> = D extends "yes" ? Int : D extends "unsure" ? any : string;
type RxFields<G extends RxGroup> = {
  readonly [E in G as RxName<E>]: E extends `${string}:${infer K}:${infer When}`
    ? When extends "maybe" ? Option<RxValue<K>> : RxValue<K> : never;
};
// written out, so that hovering shows the fields and not how they were worked out
type RxShown<T> = { [K in keyof T]: T[K] } & {};
type RxMatch<P extends string> =
  string extends P ? any : RxLong<P> extends true ? any : RxRead<P> extends { groups: infer G extends RxGroup } ? RxShown<RxFields<G>> : any;
type RxChecked<P extends string> =
  string extends P ? CompileError<"a regular expression is written as a literal">
  : RxLong<P> extends true ? unknown : RxRead<P> extends RxFail<infer M> ? CompileError<M> : unknown;
// a lexer's rule: no anchors, nothing lazy, and it has to read something
type RxRule<P extends string, Name extends string> =
  string extends P ? CompileError<"a rule's pattern is a literal">
  : RxLong<P> extends true ? unknown : RxRead<P> extends infer Read
    ? Read extends RxFail<infer M> ? CompileError<M>
      : Read extends { empty: infer Empty; seen: infer Seen }
        ? "anchor" extends Seen ? CompileError<"anchors and word boundaries have no meaning where tokens follow one another">
          : "lazy" extends Seen ? CompileError<"a lexer takes the longest match, so a repetition cannot be lazy">
          : Empty extends true ? CompileError<`the rule \`${Name}\` can match nothing`> : unknown
        : unknown
    : unknown;

declare function regex<const P extends string>(pattern: P & RxChecked<P>): Regex<RxMatch<P>>;
declare function skip<const P extends string>(pattern: P & RxRule<P, "skip">): SkipRule;
declare function lexer<const R extends LexRules>(
  rules: R & { readonly [K in keyof R]: R[K] extends string ? RxRule<R[K], K & string> : unknown },
): Lexer<KindsOf<R>>;
