import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Word = "zz" | "aa" | "mm";
const keep = (v: Word): Word => v;
const sc = schema<Word>();
const all = Do(function* () {
  const a = keep("zz");
  const b = keep("mm");
  const c = keep("zz");
  yield* print(show(list<Word>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Word>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
