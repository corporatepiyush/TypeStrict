import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Word = "zz" | "aa" | "mm";
type Box<T> = { v: T; n: Int };
const keep = (v: Box<Word>): Box<Word> => v;
const sc = schema<Box<Word>>();
const all = Do(function* () {
  const a = keep({ v: "mm", n: 1 });
  const b = keep({ v: "zz", n: 2 });
  const c = keep({ v: "mm", n: 2 });
  yield* print(show(list<Box<Word>>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Box<Word>>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
