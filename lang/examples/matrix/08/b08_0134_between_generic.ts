const keep = (v: Between<0, 9>): Between<0, 9> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(9);
  const b = keep(6);
  const c = keep(1);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(pick<Between<0, 9>>(true, a, b)));
  yield* print(show(pick<Between<0, 9>>(false, a, b)));
  yield* print(show(pair<Between<0, 9>>(b, c)));
  yield* print(show(apply((x: Between<0, 9>): List<Between<0, 9>> => list<Between<0, 9>>(x, x), a)));
  yield* print(show(twice<Between<0, 9>>((x) => x, c)));
  return yield* print(show(pair<Between<0, 9>>(a, b).map((x) => pick<Between<0, 9>>(true, x, c))));
});
export const main: Main = all;
