const keep = (v: Result<Int, Unit>): Result<Int, Unit> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(err<Unit, Int>(unit));
  const b = keep(err<Unit, Int>(unit));
  const c = keep(err<Unit, Int>(unit));
  yield* print(show(list<Result<Int, Unit>>(a, b, c)));
  yield* print(show(pick<Result<Int, Unit>>(true, a, b)));
  yield* print(show(pick<Result<Int, Unit>>(false, a, b)));
  yield* print(show(pair<Result<Int, Unit>>(b, c)));
  yield* print(show(apply<Result<Int, Unit>, List<Result<Int, Unit>>>((x) => list<Result<Int, Unit>>(x, x), a)));
  yield* print(show(twice<Result<Int, Unit>>((x) => x, c)));
  return yield* print(show(pair<Result<Int, Unit>>(a, b).map((x) => pick<Result<Int, Unit>>(true, x, c))));
});
export const main: Main = all;
