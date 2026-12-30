# What the library has

Made from the declarations in `lang/prelude` (do not edit; see `lang/compiler/reference_test.go`).
Integers (`Int`, `Byte`, `Int32`, `Integer<"u64">`) are under `Integer`, floats under `Number`,
text under `String`.

## Types to write

```ts
interface Eq<T> { readonly equals: (a: T, b: T) => boolean }
interface Ord<T> extends Eq<T> { readonly compare: (a: T, b: T) => Ordering }
interface Show<T> { readonly show: (value: T) => string }
type Ordering = { readonly tag: "less" } | { readonly tag: "equal" } | { readonly tag: "greater" };
type Main = IO<Unit, never, BuiltinEffect> | Printable;
type Option<T> = SomeCase<T> | NoneCase<T>;
type Result<T, E> = OkCase<T, E> | ErrCase<T, E>;
interface Unit { readonly [unitBrand]: true; readonly tag: "unit" }
type Natural<S extends Size = "i64"> = Integer<S> & { readonly [naturalBrand]: true };
type NonZero<S extends Size = "i64"> = Integer<S> & { readonly [nonZeroBrand]: true };
type Positive = Natural<"i64"> & NonZero<"i64">;
type Finite = number & { readonly [finiteBrand]: true };
type Between<Lo extends number, Hi extends number> = Int & InRange<Lo, Hi> & RangeProofs<Lo, Hi>;
interface Untrusted extends Inert { readonly [untrustedBrand]: true }
type DecodeError =
  | { readonly tag: "syntax" }
  | { readonly tag: "missing"; readonly field: string }
  | { readonly tag: "unexpected"; readonly field: string }
  | { readonly tag: "duplicate"; readonly field: string }
  | { readonly tag: "wrongType"; readonly field: string }
  | { readonly tag: "invalid"; readonly field: string }
  | { readonly tag: "tooLarge" };
type FileError = { readonly tag: "notFound" } | { readonly tag: "denied" } | { readonly tag: "io"; readonly reason: string };
type NetError = { readonly tag: "unreachable" } | { readonly tag: "timeout" } | { readonly tag: "status"; readonly code: Int };
type SocketError =
  | { readonly tag: "refused" }
  | { readonly tag: "closed" }
  | { readonly tag: "timedOut" }
  | { readonly tag: "tooLong" }
  | { readonly tag: "failed"; readonly reason: string };
interface Request { readonly method: string; readonly path: string; readonly body: Untrusted }
interface Response { readonly status: Int; readonly body: string }
type ParseError = { readonly line: Int; readonly column: Int; readonly expected: List<string>; readonly found: string };
type Lexeme<K extends string = string> = { readonly kind: K; readonly text: string; readonly at: Int; readonly line: Int; readonly column: Int };
```

## Bytes

```ts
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
```

## Channel

```ts
readonly send: (value: T) => IO<Unit, { readonly tag: "closed" }, "task">;
receive(): IO<Option<T>, never, "task">; // none once closed and drained
close(): IO<Unit, never, "task">;
```

## Choosing

```ts
case<const P extends AnyPattern, O>(
  pattern: P & ([Matched<R, NoInfer<P>>] extends [never] ? CompileError<"this case can never match: it is covered above, or is not a shape of the value"> : unknown),
  then: (value: Matched<R, P>) => O,
): Choosing<Rest<R, P>, Out | O>;
when<const P extends AnyPattern, O>(pattern: P, holds: (value: Matched<R, P>) => boolean, then: (value: Matched<R, P>) => O): Choosing<R, Out | O>;
else<O>(then: ((value: R) => O) & ([R] extends [never] ? CompileError<"every case is already handled"> : unknown)): Out | O;
end(this: [R] extends [never] ? Choosing<R, Out> : NotHandled<R>): Out;
```

## Dict

```ts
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
```

## ErrCase

```ts
readonly tag: "err"; readonly error: E;
```

## Fiber

```ts
join(): IO<A, E, "task">;
```

## Grammar

```ts
map<B>(f: (value: A) => B): Grammar<B>;
then<B, C>(next: Grammar<B>, join: (first: A, second: B) => C): Grammar<C>;
parse(text: string): Result<A, ParseError>;
```

## Grid

```ts
at(row: Int, column: Int): Option<number>;
mul<K extends number>(other: Grid<C, K>): Grid<R, K>;
plus(other: Grid<R, C>): Grid<R, C>;
transposed(): Grid<C, R>;
sum(): number;
cells(): List<number>; // row after row
```

## IO

```ts
map<B>(f: (value: A) => B): IO<B, E, F>;
andThen<R extends AnyIO>(f: (value: A) => R): IO<ValueOf<R>, E | ErrorOf<R>, F | EffectOf<R>>;
mapError<E2>(f: (error: E) => E2): IO<A, E2, F>;
// where this one never gives a value, as a server does not, the handler says what is given
// read through `this`: a choice between two effects, `c ? fail(e) : pure(v)`, then has one signature
recover<V, W, G extends Effect, R extends IO<[V] extends [never] ? unknown : V, unknown, Effect>>(
  this: IO<V, W, G>, f: (error: W) => R): IO<[V] extends [never] ? ValueOf<R> : V, ErrorOf<R>, G | EffectOf<R>>;
attempt(): IO<Result<A, E>, never, F>;
```

## InRange

```ts
// the sum of two ranges is a range: the bounds are added by the checker, digit by digit
plus<C extends number, D extends number>(
  other: Between<C, D> & RangeNatural0<Lo> & RangeNatural0<C>,
): Between<RangeSum<Lo, C>, RangeSum<Hi, D>>;
// the same number seen as a member of a wider range, which the checker compares
within<L extends number, H extends number>(
  this: Between<Lo, Hi> & RangeCovers<Lo, Hi, L, H>,
): Between<L, H>;
```

## Integer

```ts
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
nonZero(): Option<NonZero<S>>;
natural(): Option<Natural<S>>;
positive(): Option<Integer<S> & NonZero<S> & Natural<S>>; // at least one: a `Positive`
widen(): Converted<S, "i8" | "i16" | "i32" | "i64" | "u8" | "u16" | "u32", Int>; // the same as `toInt`
toFloat(): number;
show(): string;
min(other: Integer<S>): Integer<S>;
max(other: Integer<S>): Integer<S>;
abs(): Integer<S>; // traps for the least signed number, which has none
```

## Lexer

```ts
readonly tokens: (text: string) => Result<List<Lexeme<K>>, ParseError>;
token(kind: K): Grammar<Lexeme<K>>;
```

## List

```ts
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
```

## Monad

```ts
pure<A>(value: A): Apply<F, A>;
andThen<A, B>(value: Apply<F, A>, f: (a: A) => Apply<F, B>): Apply<F, B>;
```

## Newtype

```ts
readonly wrap: (value: Repr) => Abstract<Repr, Name>;
readonly unwrap: (value: Abstract<Repr, Name>) => Repr;
readonly order: (of: Ord<Repr>) => Ord<Abstract<Repr, Name>>;
```

## NonEmptyList

```ts
head(): T;
reduce(step: (total: T, item: T) => T): T;
max(order: Ord<T>): T;
```

## NoneCase

```ts
readonly tag: "none";
```

## Number

```ts
sqrt(): number; abs(): number; floor(): number; ceil(): number; round(): number; trunc(): number; sin(): number; cos(): number; tan(): number; asin(): number; acos(): number; atan(): number; exp(): number; log(): number;
pow(exponent: number): number;
atan2(x: number): number; // the receiver is y
min(other: number): number;
max(other: number): number;
toInt(): Option<Int>; // the whole part; none for NaN and what no Int holds
toFixed(digits: Int): string;
```

## OkCase

```ts
readonly tag: "ok"; readonly value: T;
```

## Once

```ts
take(): T;
```

## Option

```ts
map<U>(f: (value: T) => U): Option<U>;
andThen<R extends Option<unknown>>(f: (value: T) => R): Option<SomeOf<R>>;
orElse(fallback: T): T;
```

## Reader

```ts
read(): IO<Untrusted, FileError, "fs">; // for a Schema
readText(): IO<string, FileError, "fs">;
```

## Ref

```ts
read(): STM<T>;
readonly write: (value: T) => STM<Unit>;
readonly update: (f: (value: T) => T) => STM<Unit>;
```

## Refined

```ts
unwrap(): Base;
```

## Result

```ts
map<U>(f: (value: T) => U): Result<U, E>;
andThen<R extends Result<unknown, unknown>>(f: (value: T) => R): Result<OkOf<R>, E | ErrOf<R>>;
mapError<E2>(f: (error: E) => E2): Result<T, E2>;
```

## STM

```ts
map<B>(f: (value: A) => B): STM<B>;
andThen<B>(f: (value: A) => STM<B>): STM<B>;
```

## Schema

```ts
// The runtime rejects missing, unknown and duplicate fields, and limits size and depth.
decode(input: Untrusted): Result<T, DecodeError>;
readonly encode: (value: T) => string;
```

## Scope

```ts
fork<A, E, F extends Effect>(work: IO<A, E, F>): IO<Fiber<A, E>, never, F | "task">;
```

## Service

```ts
readonly use: IO<S, never, Uses<Name, S>>;
provide<A, E, F extends Effect>(implementation: S, work: IO<A, E, F>): IO<A, E, Without<F, Name>>;
```

## Socket

```ts
read(atMost: Positive): IO<Bytes, SocketError, "net">; // at least one byte
readExactly(count: Natural): IO<Bytes, SocketError, "net">;
readUntil(delimiter: Bytes, limit: Positive): IO<Bytes, SocketError, "net">; // delimiter included
write(data: Bytes): IO<Unit, SocketError, "net">;
timeoutAfter(millis: Positive): IO<Unit, never, "net">; // for every read and write from now
```

## SomeCase

```ts
readonly tag: "some"; readonly value: T;
```

## Stream

```ts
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
```

## String

```ts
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
```

## Vec

```ts
nth<I extends number>(index: I & LiteralOne<I> & LiteralOne<N> & Below<I, N>): T; // literal index into a literal length
check(index: Int): Option<Fin<N>>; // one run-time check yields the proof
get(index: Fin<N>): T; // cannot fail
map<U>(f: (item: T) => U): Vec<U, N>;
zip<U>(other: Vec<U, N>): Vec<{ readonly first: T; readonly second: U }, N>;
sameLength<M extends number>(other: Vec<T, M>): Option<Vec<T, N>>;
toList(): List<T>;
```

## Writer

```ts
write(text: string): IO<Unit, FileError, "fs">;
append(text: string): IO<Unit, FileError, "fs">;
writeBytes(data: Bytes): IO<Unit, FileError, "fs">;
appendBytes(data: Bytes): IO<Unit, FileError, "fs">;
```

## Functions and constants

```ts
const noBytes: Bytes;
function utf8(text: string): Bytes;
function byteOf(value: Byte): Bytes; // the type says it is one byte: nothing to check
// big-endian, signed and unsigned: the type says the number fits, so there is nothing to trap on
function int16be(value: Integer<"i16">): Bytes;
function word16be(value: Integer<"u16">): Bytes;
function int32be(value: Int32): Bytes;
function word32be(value: Integer<"u32">): Bytes;
function joinBytes(parts: List<Bytes>): Bytes;
function packBytes(items: List<Byte>): Bytes;
function fromBase64(text: string): Option<Bytes>;
function sha256(data: Bytes): Bytes;
function md5(data: Bytes): Bytes; // for old wire protocols, not for secrets
function hmacSha256(key: Bytes, data: Bytes): Bytes;
function pbkdf2Sha256(password: Bytes, salt: Bytes, rounds: Positive): Bytes; // 32 bytes
function randomBytes(count: Positive): IO<Bytes, never, "random">;
// Bytes from outside are still outside data: only a schema can make them a value.
function untrustedOf(data: Bytes): Untrusted;
// An environment variable as the text it is. (`environment` is for ones that hold JSON.)
function environmentText(name: string): IO<Option<string>, never, "env">;
// The words the program was started with, after its own name.
function programArguments(): IO<List<string>, never, "env">;
const anything: Wild;
function either<const A extends readonly AnyPattern[]>(...options: A): Or<A>;
function match<T>(value: T): Choosing<T, never>;
// The first error wins; if there is none, all the values.
function collect<T, E>(results: List<Result<T, E>>): Result<List<T>, E>;
function somes<T>(options: List<Option<T>>): List<T>;
// Any data as text: records, unions and lists, all the way down. A secret cannot be shown, and
// neither can what holds functions.
function show<T>(value: T): string;
function regex(pattern: string): Unresolved; // not read: the pattern is not a literal
// the compiler reads rules itself; `tsc` is given the reading in editor/regex.d.ts
function skip(pattern: string): SkipRule;
function lexer<const R extends LexRules>(rules: R): Lexer<KindsOf<R>>;
// the compiler says what a cell started with a bare literal holds, before the checker sees it
function ref<T>(initial: T & NoInfer<PlainData<T>>): STM<Ref<T>>;
const unit: Unit;
// Throwing a value away is something a program has to say.
function ignore(value: {}): Unit;
function match<U extends { readonly tag: string }, A extends Arms<U, ArmValue>>(
  value: U, arms: A & { readonly [K in Exclude<keyof A, U["tag"]>]: never }
    & (string extends U["tag"] ? CompileError<"`match` needs a union whose `tag` values are literals"> : unknown),
): ResultOf<A>;
function absurd(impossible: never): never;
function some<T>(value: T): Option<T>;
// `never` where nothing says: a bare `none()` stands for an option of anything, as in an arm
function none<T = never>(): Option<T>;
function ok<T, E = never>(value: T): Result<T, E>;
function err<const E, T = never>(error: E): Result<T, E>; // const: a tag stays itself inside an arm
function list<T>(...items: T[]): List<T>;
function filled<T>(count: Natural, value: T): List<T>; // the same value, `count` times
function generate<T>(count: Natural, at: (index: Int) => T): List<T>;
function nonEmpty<T>(first: T, ...rest: T[]): NonEmptyList<T>;
function join(parts: List<string>, separator: string): string;
// Keys are kept in the order of their data, or in an order given.
function dict<K, V>(): Dict<K, V>;
function dict<K, V>(order: Ord<K>): Dict<K, V>;
function vec<A extends unknown[]>(...items: [...A] & NoInfer<OneLength<A["length"]>>): Vec<A[number], A["length"]>;
// A list of run-time length gets a length type that exists only inside `use`.
function withVec<T, R>(items: List<T>, use: <N extends number>(v: Vec<T, N>) => R): R;
function view<T>(list: List<T>): ListView<T>; // no copy
function field<S, F>(whole: S, path: (from: S) => F): FieldOf__<S, F>;
// `validate({ name: checkName(x), age: checkAge(y) })`: the values of all, or the errors of all
// that failed, in the order written.
function validate<R extends { readonly [name: string]: { readonly tag: "ok" | "err" } }>(parts: R): Result<
  { readonly [K in keyof R]: OkPart__<R[K]> },
  List<{ [K in keyof R]: ErrPart__<R[K]> }[keyof R]>>;
// `together({ user: fetchUser, orders: fetchOrders })` runs both and gives `{ user, orders }`.
// the constraint says little on purpose: an `IO` here would be the context `pure(1)` is typed in,
// which would make its value unknown
function together<R extends { readonly [name: string]: object }>(parts: R): IO<
  { readonly [K in keyof R]: IOValue__<R[K]> },
  { [K in keyof R]: IOError__<R[K]> }[keyof R],
  { [K in keyof R]: IOEffect__<R[K]> }[keyof R] | "task">;
// ---- a property, tried on values made from the type ----
// `counterexample((n: Int) => n + 0 === n)` is `none()` when the property held every time, and
// otherwise a value it failed for, the smallest met. The same program tries the same values.
// The values are those a `schema<T>` could read, so T has its restrictions: a function or a
// sealed type cannot be made up from the outside. A mark such as `NonZero` is held to.
function counterexample<T>(
  holds: (value: T) => boolean,
  ...unable: [Undecodable<T>] extends [never] ? [] : [CompileError<"`counterexample` cannot make up values of this type">]
): Option<T>;
// ---- a hole ----
// `hole<Int>()` stands for code not yet written: compiling stops, saying what is needed there
// and what is in reach.
function hole<T>(): T;
function pure<A>(value: A): IO<A>;
function fail<const E>(error: E): IO<never, E>; // const: a literal stays itself inside a do-block
function forEach<T, B, E, F extends Effect>(items: List<T>, f: (item: T) => IO<B, E, F>): IO<List<B>, E, F>;
// Each value's own type is read first and only then asked to be printable: asked for up front,
// `Printable` would be what a whole number in the call takes itself to be.
function print<V extends unknown[]>(...values: V & { [K in keyof V]: V[K] extends Printable ? V[K] : Printable }): IO<Unit, never, "console">;
function readLine(): IO<Option<Untrusted>, never, "console">;
function now(): IO<Int, never, "clock">;
function sleep(millis: Natural): IO<Unit, never, "clock">;
function randomBelow(limit: Positive): IO<Int, never, "random">; // a number from 0 up to, not including, `limit`
function environment(name: string): IO<Option<Untrusted>, never, "env">;
function reading<A, E, F extends Effect>(
  path: string & NoInfer<Confined<A, E>>, use: (file: Reader) => IO<A, E, F>,
): IO<A, E | FileError, F | "fs">;
// Like `writing`, but what the file holds stays: for logs.
function appending<A, E, F extends Effect>(
  path: string & NoInfer<Confined<A, E>>, use: (file: Writer) => IO<A, E, F>,
): IO<A, E | FileError, F | "fs">;
function writing<A, E, F extends Effect>(
  path: string & NoInfer<Confined<A, E>>, use: (file: Writer) => IO<A, E, F>,
): IO<A, E | FileError, F | "fs">;
function exists(path: string): IO<boolean, FileError, "fs">;
function remove(path: string): IO<Unit, FileError, "fs">;
function listFiles(directory: string): IO<List<string>, FileError, "fs">; // sorted
// Folds over the lines of a file, holding one line at a time.
function foldLines<A>(path: string, start: A, step: (total: A, line: string) => A): IO<A, FileError, "fs">;
const port: Refinement<Int, "Port">;
function get(url: string): IO<Untrusted, NetError, "net">;
function post(url: string, body: string): IO<Untrusted, NetError, "net">;
// A server on a free local port that lives exactly as long as `use` runs.
function withServer<A, E, F extends Effect, G extends Effect>(
  handle: (request: Request) => IO<Response, never, F>, use: (url: string) => IO<A, E, G>,
): IO<A, E | NetError, F | G | "net">;
function serve<F extends Effect>(
  on: Refined<Int, "Port">, handle: (request: Request) => IO<Response, never, F>,
): IO<never, NetError, F | "net">;
function scoped<A, E, F extends Effect>(
  body: ((scope: Scope) => IO<A, E, F>) & NoInfer<Confined<A, E>>,
): IO<A, E, F | "task">;
function both<A, B, E1, E2, F1 extends Effect, F2 extends Effect>(
  first: IO<A, E1, F1>, second: IO<B, E2, F2>,
): IO<{ readonly first: A; readonly second: B }, E1 | E2, F1 | F2 | "task">;
function parallel<T, B, E, F extends Effect>(items: List<T>, f: (item: T) => IO<B, E, F>): IO<List<B>, E, F | "task">;
function channel<T>(capacity: Natural & PlainData<T>): IO<Channel<T>, never, "task">;
// Go's select over receives: the first channel with a value (or closed) wins.
function select<T, A, E, F extends Effect>(
  channels: List<Channel<T>>, then: (value: Option<T>, index: Int) => IO<A, E, F>,
): IO<A, E, F | "task">;
function timeout<A, E, F extends Effect>(millis: Natural, work: IO<A, E, F>): IO<Option<A>, E, F | "clock" | "task">;
function done<A>(value: A): STM<A>;
function retry<A>(): STM<A>; // wait until something read has changed
function atomically<A>(transaction: STM<A>): IO<A, never, "task">;
// [transpiler] each Name is defined exactly once, so one service cannot satisfy another.
function service<S, Name extends string>(name: Name): Service<Name, S>;
function makeDirectory(path: string): IO<Unit, FileError, "fs">; // and its parents
function renameFile(from: string, to: string): IO<Unit, FileError, "fs">; // replaces `to` at once
function fileSize(path: string): IO<Int, FileError, "fs">;
function modifiedAt(path: string): IO<import("std/time").Instant, FileError, "fs">;
function gridOf<R extends number, C extends number>(
  rows: R & NoInfer<OneLength<R>>, columns: C & NoInfer<OneLength<C>>, at: (row: Int, column: Int) => number,
): Grid<R, C>;
function text(value: number | boolean): string;
function between<Lo extends number, Hi extends number>(
  value: Int & RangeValid<NoInfer<Lo>, NoInfer<Hi>>,
): Option<Between<Lo, Hi>>;
// The integers from `from` up to but not including `to`.
function range(from: Int, to: Int): List<Int>;
function finite(value: number): Option<Finite>;
function schema<T>(
  ...unable: [Undecodable<T>] extends [never] ? [] : [CompileError<"a schema needs records, unions, lists, options and plain values only">]
): Schema<T>;
function always<A>(value: A): Grammar<A>; // reads nothing
function choice<A>(first: Grammar<A>, second: Grammar<NoInfer<A>>, ...more: Grammar<NoInfer<A>>[]): Grammar<A>;
function optional<A>(item: Grammar<A>): Grammar<Option<A>>;
function many<A>(item: Grammar<A>): Grammar<List<A>>;
function many1<A>(item: Grammar<A>): Grammar<List<A>>; // at least one
function sepBy<A, B>(item: Grammar<A>, separator: Grammar<B>): Grammar<List<A>>;
function sepBy1<A, B>(item: Grammar<A>, separator: Grammar<B>): Grammar<List<A>>;
function enclosed<O, A, C>(open: Grammar<O>, inner: Grammar<A>, close: Grammar<C>): Grammar<A>;
function chainLeft<A>(item: Grammar<A>, operator: Grammar<(left: A, right: A) => A>): Grammar<A>;
function recursive<A>(body: (self: Grammar<A>) => Grammar<A>): Grammar<A>;
function route<P extends string, F extends Effect>(
  method: HttpMethod, pattern: P & LiteralText<P>, handle: (params: PathParams<P>, request: Request) => IO<Response, never, F>,
): HttpRoute<F>;
// The first route whose method and pattern fit; 404 if none does.
function router<R extends HttpRoute<Effect>>(...routes: R[]): (request: Request) => IO<Response, never, RouteEffects<R>>;
function connecting<A, E, F extends Effect>(
  host: string & NoInfer<Confined<A, E>>, port: Refined<Int, "Port">, use: (socket: Socket) => IO<A, E, F>,
): IO<A, E | SocketError, F | "net">;
// Listens to this machine alone, or to the address in `LANG_LISTEN`. Each connection has its own task; one that fails ends alone.
function listening<F extends Effect>(
  port: Refined<Int, "Port">, handle: (socket: Socket) => IO<Unit, SocketError, F>,
): IO<never, SocketError, F | "net">;
// The same on a free port, for exactly as long as `use` runs.
function withListener<A, E, F extends Effect, G extends Effect>(
  handle: ((socket: Socket) => IO<Unit, SocketError, F>) & NoInfer<Confined<A, E>>,
  use: (port: Refined<Int, "Port">) => IO<A, E, G>,
): IO<A, E | SocketError, F | G | "net">;
function stream<T>(items: List<T>): Stream<T, "finite">;
function countFrom(first: Int): Stream<Int, "endless">;
function iterate<T>(seed: T, next: (item: T) => T): Stream<T, "endless">;
function unfold<S, T>(seed: S, step: (state: S) => Option<{ readonly item: T; readonly next: S }>): Stream<T, "endless">;
// `newtype<Int, "Even">("Even", (n) => n % 2 === 0)` makes them; `schema<T>()` runs the check
// on what it reads. [transpiler] each Name is defined exactly once, so a weaker check cannot
// forge it.
function newtype<Base, Name extends string>(name: Name, holds: (value: Base) => boolean): Refinement<Base, Name>;
// [transpiler] each Name is defined exactly once, so another module cannot forge the type.
function newtype<Repr, Name extends string>(name: Name): Newtype<Repr, Name>;
const intOrd: Ord<Int>;
const textOrd: Ord<string>;
// [transpiler] generates these from the structure of T; T may not contain functions.
function derive<T>(
  ...unable: [Opaque<T>] extends [never] ? [] : [CompileError<"`derive` needs a type made of data only, without functions">]
): Ord<T> & Show<T>;
const atKind: unique symbol;
const optionMonad: Monad<OptionKind>;
const listMonad: Monad<ListKind>;
// `Do(monad, function* (bind) { const x = yield* bind(value); ... })` for any monad. The brand
// keeps the other kinds of step out.
const stepOf: unique symbol;
function Do<F extends Kind, A>(
  monad: Monad<F>,
  body: (bind: <X>(value: Apply<F, X>) => Generator<MonadStep<F>, NoInfer<X>, unknown>) => Generator<MonadStep<F>, A | (A & []), unknown>, // `& []`: a tuple is read as one
): Apply<F, A>;
function once<T>(value: T): Once<T>; // [transpiler] one use on every path; never stored
```

## `import { ... } from "std/logic"`

```ts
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
```

## `import { ... } from "std/secrets"`

```ts
interface Secret<T> {
  readonly [secretBrand]: () => T;
  reveal<R extends string>(why: R & LiteralText<R>): T;
  readonly matches: (guess: T) => boolean; // takes the same time wherever the guess differs
  map<U>(f: (value: T) => U): Secret<U>; // still secret
}
function secret<T extends string>(value: T): Secret<string>;
```

## `import { ... } from "std/sql"`

```ts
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
```

## `import { ... } from "std/testing"`

```ts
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
```

## `import { ... } from "std/time"`

```ts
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
```

## `import { ... } from "std/units"`

```ts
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
```
