type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Result<Int, Tree>): Result<Int, Tree> => v;
const all = Do(function* () {
  const a = keep(ok<Int, Tree>(0));
  const b = keep(err<Tree, Int>({ v: 2, kids: list<Tree>({ v: 7, kids: list<Tree>({ v: 2, kids: list<Tree>() }, { v: 2, kids: list<Tree>() }) }) }));
  const c = keep(err<Tree, Int>({ v: 0, kids: list<Tree>() }));
  yield* print(show(list<Result<Int, Tree>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Result<Int, Tree>>(a, b, c)));
  yield* print(show(some<Result<Int, Tree>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
