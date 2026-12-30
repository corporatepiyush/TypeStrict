const keep = (v: string): string => v;
const all = Do(function* () {
  const a = keep("q\"uote");
  const b = keep("x y");
  const c = keep("9");
  yield* print(show(list<string>(a, b, c)));
  yield* print(show(counterexample((v: string) => v === v)));
  yield* print(show(counterexample((v: string) => list<string>(v).len() === 1)));
  yield* print(counterexample((v: string) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
