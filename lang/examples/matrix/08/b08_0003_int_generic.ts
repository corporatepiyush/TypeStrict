const keep = (v: Int): Int => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(2);
  const b = keep(2);
  const c = keep(2);
  yield* print(show(list<Int>(a, b, c)));
  yield* print(show(pick<Int>(true, a, b)));
  yield* print(show(pick<Int>(false, a, b)));
  yield* print(show(pair<Int>(b, c)));
  yield* print(show(apply((x: Int): List<Int> => list<Int>(x, x), a)));
  yield* print(show(twice<Int>((x) => x, c)));
  return yield* print(show(pair<Int>(a, b).map((x) => pick<Int>(true, x, c))));
});
export const main: Main = all;
