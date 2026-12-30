type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Dict<Int, Tree>): Dict<Int, Tree> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Tree>().set(18, { v: 2, kids: list<Tree>() }));
  const b = keep(dict<Int, Tree>());
  const c = keep(dict<Int, Tree>().set(18, { v: 2, kids: list<Tree>() }));
  const vv = vec(a, b, c);
  yield* print(show(list<Dict<Int, Tree>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Dict<Int, Tree>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
