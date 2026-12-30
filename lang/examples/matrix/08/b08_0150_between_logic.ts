import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const keep = (v: Between<0, 9>): Between<0, 9> => v;
const sc = schema<Between<0, 9>>();
const all = Do(function* () {
  const a = keep(9);
  const b = keep(8);
  const c = keep(9);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Between<0, 9>>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
