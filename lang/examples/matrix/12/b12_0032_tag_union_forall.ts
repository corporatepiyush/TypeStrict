type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
type TgUnion = { tag: "full"; v: Un } | { tag: "empty" };
const keep = (v: TgUnion): TgUnion => v;
const all = Do(function* () {
  const a = keep({ tag: "full", v: { tag: "nil" } });
  const b = keep({ tag: "full", v: { tag: "str", s: "a" } });
  const c = keep({ tag: "full", v: { tag: "nil" } });
  yield* print(show(list<TgUnion>(a, b, c)));
  yield* print(show(counterexample((v: TgUnion) => v === v)));
  yield* print(show(counterexample((v: TgUnion) => list<TgUnion>(v).len() === 1)));
  yield* print(counterexample((v: TgUnion) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
