type Box<T> = { v: T; n: Int };
const keep = (v: Box<Between<0, 9>>): Box<Between<0, 9>> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ v: 3, n: 0 });
  const b = keep({ v: 2, n: 3 });
  const c = keep({ v: 9, n: 2 });
  yield* print(show(list<Box<Between<0, 9>>>(a, b, c)));
  yield* print(show(pick<Box<Between<0, 9>>>(true, a, b)));
  yield* print(show(pick<Box<Between<0, 9>>>(false, a, b)));
  yield* print(show(pair<Box<Between<0, 9>>>(b, c)));
  yield* print(show(apply<Box<Between<0, 9>>, List<Box<Between<0, 9>>>>((x) => list<Box<Between<0, 9>>>(x, x), a)));
  yield* print(show(twice<Box<Between<0, 9>>>((x) => x, c)));
  return yield* print(show(pair<Box<Between<0, 9>>>(a, b).map((x) => pick<Box<Between<0, 9>>>(true, x, c))));
});
export const main: Main = all;
