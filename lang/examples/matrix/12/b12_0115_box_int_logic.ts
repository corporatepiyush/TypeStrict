import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Box<T> = { v: T; n: Int };
const keep = (v: Box<Int>): Box<Int> => v;
const sc = schema<Box<Int>>();
const all = Do(function* () {
  const a = keep({ v: 6, n: 1 });
  const b = keep({ v: -7, n: 1 });
  const c = keep({ v: 6, n: 1 });
  yield* print(show(list<Box<Int>>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Box<Int>>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
