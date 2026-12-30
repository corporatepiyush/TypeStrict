const held_ = <T>(x: T): T => x;
type TgInt = { tag: "full"; v: Int } | { tag: "empty" };
const keep = (v: TgInt): TgInt => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: -1 });
  const b = keep({ tag: "full", v: -3 });
  const c = keep({ tag: "full", v: -5 });
  yield* print(show(list<TgInt>(a, b, c)));
  yield* print(a === b);
  yield* print(a !== b);
  yield* print(a === a);
  yield* print(a === keep({ tag: "full", v: -1 }));
  yield* print(list<TgInt>(a, b) === list<TgInt>(a, c));
  yield* print(some<TgInt>(a) === some<TgInt>(b));
  yield* print(some<TgInt>(c) === none<TgInt>());
  return yield* print(held_({ p: a, q: b }) === held_({ p: a, q: c }));
});
export const main: Main = all;
