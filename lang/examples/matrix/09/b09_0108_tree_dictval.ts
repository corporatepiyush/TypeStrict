type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const all = Do(function* () {
  const a = keep({ v: 1, kids: list<Tree>() });
  const b = keep({ v: 8, kids: list<Tree>({ v: 0, kids: list<Tree>() }) });
  const c = keep({ v: 1, kids: list<Tree>() });
  const dv = dict<Int, Tree>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Tree>(), (acc, _n, v) => acc.concat(list<Tree>(v)))));
  return yield* print(dv === dict<Int, Tree>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
