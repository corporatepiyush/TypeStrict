type Tree = { v: Int; kids: List<Tree> };
type TgTree = { tag: "full"; v: Tree } | { tag: "empty" };
const keep = (v: TgTree): TgTree => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: { v: 9, kids: list<Tree>({ v: 1, kids: list<Tree>({ v: 8, kids: list<Tree>() }, { v: 7, kids: list<Tree>() }) }) } });
  const b = keep({ tag: "full", v: { v: 0, kids: list<Tree>({ v: 0, kids: list<Tree>({ v: 6, kids: list<Tree>() }) }, { v: 9, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }) } });
  const c = keep({ tag: "full", v: { v: 5, kids: list<Tree>({ v: 0, kids: list<Tree>({ v: 9, kids: list<Tree>() }) }, { v: 2, kids: list<Tree>({ v: 4, kids: list<Tree>() }) }) } });
  const dv = dict<Int, TgTree>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<TgTree>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<TgTree>(), (acc, _n, v) => acc.concat(list<TgTree>(v)))));
  return yield* print(dv === dict<Int, TgTree>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
