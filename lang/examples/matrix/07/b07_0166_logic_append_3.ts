import { allOf, anyOf, fresh, delayed, same, prepend, emptyList, known, solve, fields, Term, Goal } from "std/logic";
const lists = schema<List<Int>>();
type P = { a: List<Int>; b: List<Int> };
const pairs = schema<P>();
const appendo = (a: Term<List<Int>>, b: Term<List<Int>>, c: Term<List<Int>>): Goal => anyOf(
  allOf(same(a, emptyList<Int>()), same(b, c)),
  fresh<Int>((h) => fresh<List<Int>>((t) => fresh<List<Int>>((r) => allOf(same(a, prepend(h, t)), same(c, prepend(h, r)), delayed(() => appendo(t, b, r)))))),
);
export const main: Main = Do(function* () {
  yield* print(show(solve(pairs, 50, 100000, (p) => fresh<List<Int>>((a) => fresh<List<Int>>((b) => allOf(same(p, fields<P>({ a: a, b: b })), appendo(a, b, known(lists, list<Int>(5, 5, 5, 5, 5, 5)))))))));
  yield* print(show(solve(lists, 5, 100000, (c) => appendo(known(lists, list<Int>(5, 5, 5, 5, 5, 5)), known(lists, list(9)), c))));
  return yield* print(show(solve(lists, 5, 100000, (a) => appendo(a, known(lists, list(9)), known(lists, list<Int>(5, 5, 5, 5, 5, 5))))));
});
