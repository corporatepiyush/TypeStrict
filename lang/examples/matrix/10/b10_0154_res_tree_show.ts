type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Result<Tree, string>): Result<Tree, string> => v;
const all = Do(function* () {
  const a = keep(ok<Tree, string>({ v: 7, kids: list<Tree>() }));
  const b = keep(ok<Tree, string>({ v: 0, kids: list<Tree>() }));
  const c = keep(ok<Tree, string>({ v: 7, kids: list<Tree>() }));
  yield* print(show(list<Result<Tree, string>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Result<Tree, string>>(a, b, c)));
  yield* print(show(some<Result<Tree, string>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
