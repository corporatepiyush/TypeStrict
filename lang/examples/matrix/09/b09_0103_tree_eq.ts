const held_ = <T>(x: T): T => x;
type Tree = { v: Int; kids: List<Tree> };
const keep = (v: Tree): Tree => v;
const all = Do(function* () {
  const a = keep({ v: 5, kids: list<Tree>() });
  const b = keep({ v: 7, kids: list<Tree>() });
  const c = keep({ v: 5, kids: list<Tree>() });
  yield* print(show(list<Tree>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ v: 5, kids: list<Tree>() }));
  yield* print(list<Tree>(a, b) === list<Tree>(a, c));
  yield* print(some<Tree>(a) === some<Tree>(b));
  yield* print(some<Tree>(c) === none<Tree>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
