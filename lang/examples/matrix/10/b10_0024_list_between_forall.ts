const keep = (v: List<Between<0, 9>>): List<Between<0, 9>> => v;
const all = Do(function* () {
  const a = keep(list<Between<0, 9>>(7));
  const b = keep(list<Between<0, 9>>(8));
  const c = keep(list<Between<0, 9>>(7));
  yield* print(show(list<List<Between<0, 9>>>(a, b, c)));
  yield* print(show(counterexample((v: List<Between<0, 9>>) => v === v)));
  yield* print(show(counterexample((v: List<Between<0, 9>>) => list<List<Between<0, 9>>>(v).len() === 1)));
  yield* print(counterexample((v: List<Between<0, 9>>) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
