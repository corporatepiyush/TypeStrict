type TgTuple = { tag: "full"; v: [Int, string] } | { tag: "empty" };
const keep = (v: TgTuple): TgTuple => v;
const all = Do(function* () {
  const a = keep({ tag: "empty" });
  const b = keep({ tag: "empty" });
  const c = keep({ tag: "full", v: [-1, "B"] });
  yield* print(show(list<TgTuple>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<TgTuple>(a, b, c)));
  yield* print(show(some<TgTuple>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
