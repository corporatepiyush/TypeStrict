const held_ = <T>(x: T): T => x;
type TgText = { tag: "full"; v: string } | { tag: "empty" };
const keep = (v: TgText): TgText => v;
const all = Do(function* () {
  const a = keep({ tag: "empty" });
  const b = keep({ tag: "full", v: "x y" });
  const c = keep({ tag: "empty" });
  yield* print(show(list<TgText>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ tag: "empty" }));
  yield* print(list<TgText>(a, b) === list<TgText>(a, c));
  yield* print(some<TgText>(a) === some<TgText>(b));
  yield* print(some<TgText>(c) === none<TgText>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
