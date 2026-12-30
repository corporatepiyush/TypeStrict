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
