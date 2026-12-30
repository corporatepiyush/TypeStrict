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
