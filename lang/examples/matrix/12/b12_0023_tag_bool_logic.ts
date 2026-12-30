import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type TgBool = { tag: "full"; v: boolean } | { tag: "empty" };
const keep = (v: TgBool): TgBool => v;
const sc = schema<TgBool>();
const all = Do(function* () {
  const a = keep({ tag: "full", v: false });
  const b = keep({ tag: "full", v: false });
  const c = keep({ tag: "empty" });
  yield* print(show(list<TgBool>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<TgBool>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
