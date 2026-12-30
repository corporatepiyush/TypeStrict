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
