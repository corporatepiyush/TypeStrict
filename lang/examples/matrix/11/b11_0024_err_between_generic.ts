const keep = (v: Result<Int, Between<0, 9>>): Result<Int, Between<0, 9>> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(err<Between<0, 9>, Int>(2));
  const b = keep(ok<Int, Between<0, 9>>(0));
  const c = keep(err<Between<0, 9>, Int>(2));
  yield* print(show(list<Result<Int, Between<0, 9>>>(a, b, c)));
  yield* print(show(pick<Result<Int, Between<0, 9>>>(true, a, b)));
  yield* print(show(pick<Result<Int, Between<0, 9>>>(false, a, b)));
  yield* print(show(pair<Result<Int, Between<0, 9>>>(b, c)));
  yield* print(show(apply<Result<Int, Between<0, 9>>, List<Result<Int, Between<0, 9>>>>((x) => list<Result<Int, Between<0, 9>>>(x, x), a)));
  yield* print(show(twice<Result<Int, Between<0, 9>>>((x) => x, c)));
  return yield* print(show(pair<Result<Int, Between<0, 9>>>(a, b).map((x) => pick<Result<Int, Between<0, 9>>>(true, x, c))));
});
export const main: Main = all;
