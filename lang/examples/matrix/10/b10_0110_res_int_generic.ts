const keep = (v: Result<Int, string>): Result<Int, string> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(err<string, Int>("B"));
  const b = keep(ok<Int, string>(-3));
  const c = keep(err<string, Int>("<a&b>"));
  yield* print(show(list<Result<Int, string>>(a, b, c)));
  yield* print(show(pick<Result<Int, string>>(true, a, b)));
  yield* print(show(pick<Result<Int, string>>(false, a, b)));
  yield* print(show(pair<Result<Int, string>>(b, c)));
  yield* print(show(apply<Result<Int, string>, List<Result<Int, string>>>((x) => list<Result<Int, string>>(x, x), a)));
  yield* print(show(twice<Result<Int, string>>((x) => x, c)));
  return yield* print(show(pair<Result<Int, string>>(a, b).map((x) => pick<Result<Int, string>>(true, x, c))));
});
export const main: Main = all;
