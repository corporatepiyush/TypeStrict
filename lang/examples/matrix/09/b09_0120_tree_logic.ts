import { allOf, anyOf, fresh, known, same, solve } from "std/logic";
type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const sc = schema<Tree>();
const all = Do(function* () {
  const a = keep({ v: 7, kids: list<Tree>({ v: 9, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }, { v: 7, kids: list<Tree>({ v: 7, kids: list<Tree>() }) }) });
  const b = keep({ v: 0, kids: list<Tree>({ v: 6, kids: list<Tree>() }) });
  const c = keep({ v: 7, kids: list<Tree>({ v: 9, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }, { v: 7, kids: list<Tree>({ v: 7, kids: list<Tree>() }) }) });
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(solve(sc, 3, 100, (q) => same(q, known(sc, a)))));
  yield* print(show(solve(sc, 3, 100, (q) => anyOf(same(q, known(sc, a)), same(q, known(sc, b))))));
  yield* print(show(solve(sc, 3, 100, (q) => allOf(same(q, known(sc, a)), same(q, known(sc, c))))));
  return yield* print(show(solve(sc, 3, 100, (q) => fresh<Tree>((m) => allOf(same(m, known(sc, b)), same(q, m))))));
});
export const main: Main = all;
