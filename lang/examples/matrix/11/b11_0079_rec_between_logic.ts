import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type RcBetween = { x: Between<0, 9>; k: Int };
const keep = (v: RcBetween): RcBetween => v;
const sc = schema<RcBetween>();
const all = Do(function* () {
  const a = keep({ x: 2, k: 3 });
  const b = keep({ x: 4, k: 3 });
  const c = keep({ x: 2, k: 3 });
  yield* print(show(list<RcBetween>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<RcBetween>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
