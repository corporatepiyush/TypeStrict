import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const sc = schema<Flat>();
const all = Do(function* () {
  const a = keep({ n: 3, s: "new\nline" });
  const b = keep({ n: -1, s: "new\nline" });
  const c = keep({ n: -3, s: "<a&b>" });
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Flat>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
