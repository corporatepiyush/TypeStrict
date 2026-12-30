import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const keep = (v: List<number>): List<number> => v;
const sc = schema<List<number>>();
const all = Do(function* () {
  const a = keep(list<number>(0.0));
  const b = keep(list<number>(2.25, 0.0));
  const c = keep(list<number>(1234567.5, 0.125, 1234567.5));
  yield* print(show(list<List<number>>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<List<number>>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
