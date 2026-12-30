type Tree = { v: Int; kids: List<Tree> };
const keep = (v: [Tree, Int]): [Tree, Int] => v;
const all = Do(function* () {
  const a = keep([{ v: 9, kids: list<Tree>({ v: 3, kids: list<Tree>() }) }, 1]);
  const b = keep([{ v: 3, kids: list<Tree>() }, 2]);
  const c = keep([{ v: 9, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 9, kids: list<Tree>() }, { v: 5, kids: list<Tree>() }) }) }, 0]);
  const vv = vec(a, b, c);
  yield* print(show(list<[Tree, Int]>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<[Tree, Int]>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
