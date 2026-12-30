import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
const keep = (v: string): string => v;
const sc = schema<string>();
const all = Do(function* () {
  const a = keep("日本");
  const b = keep("bee");
  const c = keep("9");
  yield* print(show(list<string>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<string>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
