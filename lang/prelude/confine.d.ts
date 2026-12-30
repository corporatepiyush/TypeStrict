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
