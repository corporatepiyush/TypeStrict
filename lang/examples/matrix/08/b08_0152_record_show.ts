type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const all = Do(function* () {
  const a = keep({ n: 1, s: "x y" });
  const b = keep({ n: -2, s: "<a&b>" });
  const c = keep({ n: 1, s: "x y" });
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(some<Flat>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
