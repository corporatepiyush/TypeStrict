const keep = (v: number): number => v;
const all = Do(function* () {
  const a = keep(0.125);
  const b = keep(0.0);
  const c = keep(0.125);
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(counterexample((v: number) => v === v)));
  yield* print(show(counterexample((v: number) => list<number>(v).len() === 1)));
  yield* print(counterexample((v: number) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
