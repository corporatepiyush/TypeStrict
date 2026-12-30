type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const rep = (n: Int, x: Tree, acc: List<Tree>): List<Tree> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Tree>, d: Tree): Tree => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep({ v: 6, kids: list<Tree>({ v: 8, kids: list<Tree>() }, { v: 8, kids: list<Tree>({ v: 3, kids: list<Tree>() }) }) });
  const b = keep({ v: 3, kids: list<Tree>({ v: 3, kids: list<Tree>({ v: 5, kids: list<Tree>() }) }, { v: 0, kids: list<Tree>({ v: 3, kids: list<Tree>() }) }) });
  const c = keep({ v: 6, kids: list<Tree>({ v: 8, kids: list<Tree>() }, { v: 8, kids: list<Tree>({ v: 3, kids: list<Tree>() }) }) });
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(show(rep(3, a, list<Tree>())));
  yield* print(rep(20000, b, list<Tree>()).len());
  yield* print(show(last_(list<Tree>(a, b, c), a)));
  yield* print(show(last_(list<Tree>(), b)));
  yield* print(show(rep(2000, c, list<Tree>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
