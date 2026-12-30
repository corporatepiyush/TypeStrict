import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: [Un, Int]): [Un, Int] => v;
const sc = schema<[Un, Int]>();
const all = Do(function* () {
  const a = keep([{ tag: "str", s: "日本" }, 0]);
  const b = keep([{ tag: "num", n: 0 }, 2]);
  const c = keep([{ tag: "str", s: "x y" }, 1]);
  yield* print(show(list<[Un, Int]>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<[Un, Int]>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
