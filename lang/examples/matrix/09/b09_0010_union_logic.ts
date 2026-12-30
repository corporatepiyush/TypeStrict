import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const sc = schema<Un>();
const all = Do(function* () {
  const a = keep({ tag: "str", s: "bee" });
  const b = keep({ tag: "num", n: 3 });
  const c = keep({ tag: "num", n: -1 });
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Un>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
