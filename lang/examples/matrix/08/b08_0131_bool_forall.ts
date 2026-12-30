const keep = (v: boolean): boolean => v;
const all = Do(function* () {
  const a = keep(true);
  const b = keep(false);
  const c = keep(false);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(show(counterexample((v: boolean) => v === v)));
  yield* print(show(counterexample((v: boolean) => list<boolean>(v).len() === 1)));
  yield* print(counterexample((v: boolean) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
