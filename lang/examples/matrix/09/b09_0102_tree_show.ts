type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const all = Do(function* () {
  const a = keep({ v: 0, kids: list<Tree>({ v: 9, kids: list<Tree>({ v: 6, kids: list<Tree>() }, { v: 4, kids: list<Tree>() }) }) });
  const b = keep({ v: 4, kids: list<Tree>({ v: 4, kids: list<Tree>({ v: 7, kids: list<Tree>() }) }, { v: 6, kids: list<Tree>() }) });
  const c = keep({ v: 6, kids: list<Tree>({ v: 0, kids: list<Tree>() }) });
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(some<Tree>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
