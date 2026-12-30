import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Tree = { v: Int; kids: List<Tree> };
type Box<T> = { v: T; n: Int };
const keep = (v: Box<Tree>): Box<Tree> => v;
const sc = schema<Box<Tree>>();
const all = Do(function* () {
  const a = keep({ v: { v: 8, kids: list<Tree>({ v: 0, kids: list<Tree>({ v: 1, kids: list<Tree>() }, { v: 8, kids: list<Tree>() }) }, { v: 0, kids: list<Tree>({ v: 6, kids: list<Tree>() }) }) }, n: 3 });
  const b = keep({ v: { v: 2, kids: list<Tree>({ v: 4, kids: list<Tree>() }) }, n: 0 });
  const c = keep({ v: { v: 0, kids: list<Tree>() }, n: 2 });
  yield* print(show(list<Box<Tree>>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Box<Tree>>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
