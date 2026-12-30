const keep = (v: Between<0, 9>): Between<0, 9> => v;
const all = Do(function* () {
  const a = keep(8);
  const b = keep(6);
  const c = keep(0);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(counterexample((v: Between<0, 9>) => v === v)));
  yield* print(show(counterexample((v: Between<0, 9>) => list<Between<0, 9>>(v).len() === 1)));
  yield* print(counterexample((v: Between<0, 9>) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
