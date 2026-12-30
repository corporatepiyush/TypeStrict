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
