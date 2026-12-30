type TgUnit = { tag: "full"; v: Unit } | { tag: "empty" };
const keep = (v: TgUnit): TgUnit => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: unit });
  const b = keep({ tag: "empty" });
  const c = keep({ tag: "full", v: unit });
  yield* print(show(list<TgUnit>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<TgUnit>(a, b, c)));
  yield* print(show(some<TgUnit>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
