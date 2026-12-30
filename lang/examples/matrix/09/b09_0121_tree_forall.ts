type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const all = Do(function* () {
  const a = keep({ v: 6, kids: list<Tree>({ v: 1, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }, { v: 3, kids: list<Tree>() }) });
  const b = keep({ v: 8, kids: list<Tree>({ v: 3, kids: list<Tree>({ v: 2, kids: list<Tree>() }, { v: 3, kids: list<Tree>() }) }) });
  const c = keep({ v: 0, kids: list<Tree>() });
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(counterexample((v: Tree) => v === v)));
  yield* print(show(counterexample((v: Tree) => list<Tree>(v).len() === 1)));
  yield* print(counterexample((v: Tree) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
