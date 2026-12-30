import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const keep = (v: number): number => v;
const sc = schema<number>();
const all = Do(function* () {
  const a = keep(0.0);
  const b = keep(0.125);
  const c = keep(0.0);
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<number>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
