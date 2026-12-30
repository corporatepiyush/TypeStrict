const held_ = <T>(x: T): T => x;
type Tree = { v: Int; kids: List<Tree> };
type TgTree = { tag: "full"; v: Tree } | { tag: "empty" };
const keep = (v: TgTree): TgTree => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: { v: 0, kids: list<Tree>({ v: 4, kids: list<Tree>() }) } });
  const b = keep({ tag: "full", v: { v: 8, kids: list<Tree>() } });
  const c = keep({ tag: "full", v: { v: 0, kids: list<Tree>({ v: 4, kids: list<Tree>() }) } });
  yield* print(show(list<TgTree>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ tag: "full", v: { v: 0, kids: list<Tree>({ v: 4, kids: list<Tree>() }) } }));
  yield* print(list<TgTree>(a, b) === list<TgTree>(a, c));
  yield* print(some<TgTree>(a) === some<TgTree>(b));
  yield* print(some<TgTree>(c) === none<TgTree>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
