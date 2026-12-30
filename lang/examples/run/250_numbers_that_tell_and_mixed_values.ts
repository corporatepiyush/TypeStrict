// Unions told apart by a number, mixed unions compared and put in order, and a record that
// holds itself at a larger type.
type S = { code: 1; a: Int } | { code: 2; b: Int };
type V = Int | string;
type W = Int | { a: Int };
type Deep<T> = { item: T; more: Option<Deep<List<T>>> };

const f = (s: S): Int => (s.code === 1 ? s.a : s.b);
const eq = (a: W, b: W): boolean => a === b;
const d: Deep<Int> = { item: 1, more: some({ item: list(2), more: none() }) };

export const main: Main = print(
  f({ code: 1, a: 10 }),
  f({ code: 2, b: 20 }),
  show(list<V>(2, "a", 1).sorted()),
  dict<V, Int>().set("b", 1).set(2, 2).size(),
  eq(1, 1),
  eq({ a: 1 }, { a: 1 }),
  eq(1, { a: 1 }),
  show(d),
  d === d,
);
