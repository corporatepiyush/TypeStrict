import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const keep = (v: [number, Int]): [number, Int] => v;
const sc = schema<[number, Int]>();
const all = Do(function* () {
  const a = keep([-2.5, 2]);
  const b = keep([1234567.5, 2]);
  const c = keep([-2.5, 2]);
  yield* print(show(list<[number, Int]>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<[number, Int]>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
