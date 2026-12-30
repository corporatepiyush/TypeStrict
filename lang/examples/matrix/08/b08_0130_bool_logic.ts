import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const keep = (v: boolean): boolean => v;
const sc = schema<boolean>();
const all = Do(function* () {
  const a = keep(true);
  const b = keep(true);
  const c = keep(true);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<boolean>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
