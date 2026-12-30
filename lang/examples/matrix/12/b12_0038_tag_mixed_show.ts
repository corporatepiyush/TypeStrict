type IntOrText = Int | string;
type TgMixed = { tag: "full"; v: IntOrText } | { tag: "empty" };
const keep = (v: TgMixed): TgMixed => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: -3 });
  const b = keep({ tag: "full", v: -1 });
  const c = keep({ tag: "full", v: 1 });
  yield* print(show(list<TgMixed>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<TgMixed>(a, b, c)));
  yield* print(show(some<TgMixed>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
