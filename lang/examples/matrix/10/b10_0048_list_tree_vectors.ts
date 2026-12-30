type Tree = { v: Int; kids: List<Tree> };
const keep = (v: List<Tree>): List<Tree> => v;
const all = Do(function* () {
  const a = keep(list<Tree>({ v: 7, kids: list<Tree>({ v: 3, kids: list<Tree>({ v: 0, kids: list<Tree>() }) }) }, { v: 8, kids: list<Tree>({ v: 1, kids: list<Tree>({ v: 9, kids: list<Tree>() }) }, { v: 1, kids: list<Tree>() }) }, { v: 9, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 8, kids: list<Tree>() }, { v: 5, kids: list<Tree>() }) }) }));
  const b = keep(list<Tree>());
  const c = keep(list<Tree>({ v: 1, kids: list<Tree>({ v: 6, kids: list<Tree>({ v: 8, kids: list<Tree>() }, { v: 9, kids: list<Tree>() }) }) }, { v: 2, kids: list<Tree>() }, { v: 6, kids: list<Tree>({ v: 8, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }) }));
  const vv = vec(a, b, c);
  yield* print(show(list<List<Tree>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<List<Tree>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
