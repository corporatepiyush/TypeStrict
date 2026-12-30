type Tree = { v: Int; kids: List<Tree> };
const keep = (v: [Tree, Int]): [Tree, Int] => v;
const all = Do(function* () {
  const a = keep([{ v: 7, kids: list<Tree>() }, 2]);
  const b = keep([{ v: 0, kids: list<Tree>({ v: 4, kids: list<Tree>() }, { v: 3, kids: list<Tree>({ v: 5, kids: list<Tree>() }, { v: 3, kids: list<Tree>() }) }) }, 1]);
  const c = keep([{ v: 1, kids: list<Tree>({ v: 4, kids: list<Tree>({ v: 7, kids: list<Tree>() }, { v: 1, kids: list<Tree>() }) }) }, 1]);
  yield* print(show(list<[Tree, Int]>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<[Tree, Int]>(a, b, c)));
  yield* print(show(some<[Tree, Int]>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
