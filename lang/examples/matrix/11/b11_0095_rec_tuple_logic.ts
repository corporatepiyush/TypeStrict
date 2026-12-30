import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type RcTuple = { x: [Int, string]; k: Int };
const keep = (v: RcTuple): RcTuple => v;
const sc = schema<RcTuple>();
const all = Do(function* () {
  const a = keep({ x: [-1, "10"], k: 1 });
  const b = keep({ x: [0, "x y"], k: 2 });
  const c = keep({ x: [-1, "10"], k: 1 });
  yield* print(show(list<RcTuple>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<RcTuple>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
