type RcText = { x: string; k: Int };
const keep = (v: RcText): RcText => v;
const all = Do(function* () {
  const a = keep({ x: "", k: 3 });
  const b = keep({ x: "q\"uote", k: 2 });
  const c = keep({ x: "back\\slash", k: 2 });
  yield* print(show(list<RcText>(a, b, c)));
  yield* print(show(counterexample((v: RcText) => v === v)));
  yield* print(show(counterexample((v: RcText) => list<RcText>(v).len() === 1)));
  yield* print(counterexample((v: RcText) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
