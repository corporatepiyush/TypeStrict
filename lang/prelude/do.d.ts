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
