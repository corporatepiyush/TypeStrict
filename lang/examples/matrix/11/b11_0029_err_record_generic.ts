type Flat = { n: Int; s: string };
const keep = (v: Result<Int, Flat>): Result<Int, Flat> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(ok<Int, Flat>(8));
  const b = keep(err<Flat, Int>({ n: 1, s: "back\\slash" }));
  const c = keep(err<Flat, Int>({ n: 1, s: "é😀" }));
  yield* print(show(list<Result<Int, Flat>>(a, b, c)));
  yield* print(show(pick<Result<Int, Flat>>(true, a, b)));
  yield* print(show(pick<Result<Int, Flat>>(false, a, b)));
  yield* print(show(pair<Result<Int, Flat>>(b, c)));
  yield* print(show(apply<Result<Int, Flat>, List<Result<Int, Flat>>>((x) => list<Result<Int, Flat>>(x, x), a)));
  yield* print(show(twice<Result<Int, Flat>>((x) => x, c)));
  return yield* print(show(pair<Result<Int, Flat>>(a, b).map((x) => pick<Result<Int, Flat>>(true, x, c))));
});
export const main: Main = all;
