type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const all = Do(function* () {
  const a = keep({ n: 3, s: "日本" });
  const b = keep({ n: 2, s: "{}" });
  const c = keep({ n: -1, s: "é😀" });
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(counterexample((v: Flat) => v === v)));
  yield* print(show(counterexample((v: Flat) => list<Flat>(v).len() === 1)));
  yield* print(counterexample((v: Flat) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
