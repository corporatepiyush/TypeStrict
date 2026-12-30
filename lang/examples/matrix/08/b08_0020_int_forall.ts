const keep = (v: Int): Int => v;
const all = Do(function* () {
  const a = keep(2);
  const b = keep(1000000007);
  const c = keep(2);
  yield* print(show(list<Int>(a, b, c)));
  yield* print(show(counterexample((v: Int) => v === v)));
  yield* print(show(counterexample((v: Int) => list<Int>(v).len() === 1)));
  yield* print(counterexample((v: Int) => show(v) === show(v)) === none());
  return yield* print(show(a));
});
export const main: Main = all;
