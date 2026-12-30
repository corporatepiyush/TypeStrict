type TgI8 = { tag: "full"; v: Integer<"i8"> } | { tag: "empty" };
const keep = (v: TgI8): TgI8 => v;
const all = Do(function* () {
  const a = keep({ tag: "empty" });
  const b = keep({ tag: "full", v: 127 });
  const c = keep({ tag: "empty" });
  yield* print(show(list<TgI8>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<TgI8>(a, b, c)));
  yield* print(show(some<TgI8>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
