type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Option<Tree>): Option<Tree> => v;
const rep = (n: Int, x: Option<Tree>, acc: List<Option<Tree>>): List<Option<Tree>> => n === 0 ? acc : rep(n - 1, x, acc.append(x));
const last_ = (l: List<Option<Tree>>, d: Option<Tree>): Option<Tree> => match(view(l), { nil: () => d, cons: (c) => last_(c.tail, c.head) });
const all = Do(function* () {
  const a = keep(some<Tree>({ v: 4, kids: list<Tree>({ v: 7, kids: list<Tree>() }) }));
  const b = keep(none<Tree>());
  const c = keep(none<Tree>());
  yield* print(show(list<Option<Tree>>(a, b, c)));
  yield* print(show(rep(3, a, list<Option<Tree>>())));
  yield* print(rep(20000, b, list<Option<Tree>>()).len());
  yield* print(show(last_(list<Option<Tree>>(a, b, c), a)));
  yield* print(show(last_(list<Option<Tree>>(), b)));
  yield* print(show(rep(2000, c, list<Option<Tree>>()).filter((v) => v === c).len()));
  yield* print(show(generate(3, (i) => i === 1 ? keep(a) : keep(b))));
  return yield* print(show(filled(2, c)));
});
export const main: Main = all;
