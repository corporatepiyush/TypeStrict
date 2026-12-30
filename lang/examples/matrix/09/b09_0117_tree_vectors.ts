type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const all = Do(function* () {
  const a = keep({ v: 1, kids: list<Tree>() });
  const b = keep({ v: 0, kids: list<Tree>({ v: 4, kids: list<Tree>({ v: 3, kids: list<Tree>() }, { v: 1, kids: list<Tree>() }) }) });
  const c = keep({ v: 6, kids: list<Tree>() });
  const vv = vec(a, b, c);
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Tree>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
