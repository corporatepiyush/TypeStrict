type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const all = Do(function* () {
  const a = keep({ tag: "num", n: -3 });
  const b = keep({ tag: "nil" });
  const c = keep({ tag: "nil" });
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(counterexample((v: Un) => v === v)));
  yield* print(show(counterexample((v: Un) => list<Un>(v).len() === 1)));
  yield* print(counterexample((v: Un) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
