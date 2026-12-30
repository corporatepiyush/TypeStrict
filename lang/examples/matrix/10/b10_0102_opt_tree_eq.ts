const held_ = <T>(x: T): T => x;
type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Option<Tree>): Option<Tree> => v;
const all = Do(function* () {
  const a = keep(some<Tree>({ v: 2, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }, { v: 8, kids: list<Tree>({ v: 7, kids: list<Tree>() }, { v: 5, kids: list<Tree>() }) }) }));
  const b = keep(none<Tree>());
  const c = keep(some<Tree>({ v: 2, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }, { v: 8, kids: list<Tree>({ v: 7, kids: list<Tree>() }, { v: 5, kids: list<Tree>() }) }) }));
  yield* print(show(list<Option<Tree>>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep(some<Tree>({ v: 2, kids: list<Tree>({ v: 2, kids: list<Tree>({ v: 8, kids: list<Tree>() }) }, { v: 8, kids: list<Tree>({ v: 7, kids: list<Tree>() }, { v: 5, kids: list<Tree>() }) }) })));
  yield* print(list<Option<Tree>>(a, b) === list<Option<Tree>>(a, c));
  yield* print(some<Option<Tree>>(a) === some<Option<Tree>>(b));
  yield* print(some<Option<Tree>>(c) === none<Option<Tree>>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
