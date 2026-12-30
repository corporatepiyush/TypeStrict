import { allOf, anyOf, fresh, delayed, same, prepend, known, solve, num, holds, Term, Goal } from "std/logic";
const ints = schema<Int>();
const lists = schema<List<Int>>();
const member = (x: Term<Int>, l: Term<List<Int>>): Goal => fresh<Int>((h) => fresh<List<Int>>((t) => allOf(same(l, prepend(h, t)), anyOf(same(x, h), delayed(() => member(x, t))))));
export const main: Main = Do(function* () {
  yield* print(show(solve(ints, 50, 100000, (x) => member(x, known(lists, list<Int>(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11))))));
  yield* print(show(solve(ints, 2, 100000, (x) => member(x, known(lists, list<Int>(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11))))));
  yield* print(show(solve(ints, 50, 100000, (x) => allOf(member(x, known(lists, list<Int>(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11))), holds(x, ints, (v) => v > 2)))));
  return yield* print(show(solve(ints, 50, 100000, (x) => allOf(member(x, known(lists, list<Int>(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11))), same(x, num(1))))));
});
