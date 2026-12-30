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

