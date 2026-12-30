const keep = (v: Option<number>): Option<number> => v;
const all = Do(function* () {
  const a = keep(some<number>(4.0));
  const b = keep(none<number>());
  const c = keep(none<number>());
  yield* print(show(list<Option<number>>(a, b, c)));
  yield* print(show(counterexample((v: Option<number>) => v === v)));
  yield* print(show(counterexample((v: Option<number>) => list<Option<number>>(v).len() === 1)));
  yield* print(counterexample((v: Option<number>) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
