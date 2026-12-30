type Tree = { v: Int; kids: List<Tree> };
type RcTree = { x: Tree; k: Int };
const keep = (v: RcTree): RcTree => v;
const all = Do(function* () {
  const a = keep({ x: { v: 2, kids: list<Tree>({ v: 1, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }, { v: 6, kids: list<Tree>({ v: 9, kids: list<Tree>() }) }) }, k: 0 });
  const b = keep({ x: { v: 8, kids: list<Tree>() }, k: 1 });
  const c = keep({ x: { v: 7, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 7, kids: list<Tree>() }, { v: 7, kids: list<Tree>() }) }) }, k: 3 });
  yield* print(show(list<RcTree>(a, b, c)));
  yield* print(show(counterexample((v: RcTree) => v === v)));
  yield* print(show(counterexample((v: RcTree) => list<RcTree>(v).len() === 1)));
  yield* print(counterexample((v: RcTree) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
