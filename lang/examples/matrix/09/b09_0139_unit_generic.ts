const keep = (v: Unit): Unit => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(unit);
  const b = keep(unit);
  const c = keep(unit);
  yield* print(show(list<Unit>(a, b, c)));
  yield* print(show(pick<Unit>(true, a, b)));
  yield* print(show(pick<Unit>(false, a, b)));
  yield* print(show(pair<Unit>(b, c)));
  yield* print(show(apply<Unit, List<Unit>>((x) => list<Unit>(x, x), a)));
  yield* print(show(twice<Unit>((x) => x, c)));
  return yield* print(show(pair<Unit>(a, b).map((x) => pick<Unit>(true, x, c))));
});
export const main: Main = all;
