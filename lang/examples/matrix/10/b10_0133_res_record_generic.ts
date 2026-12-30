type Flat = { n: Int; s: string };
const keep = (v: Result<Flat, string>): Result<Flat, string> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(ok<Flat, string>({ n: -3, s: "B" }));
  const b = keep(ok<Flat, string>({ n: 3, s: "{}" }));
  const c = keep(ok<Flat, string>({ n: -3, s: "B" }));
  yield* print(show(list<Result<Flat, string>>(a, b, c)));
  yield* print(show(pick<Result<Flat, string>>(true, a, b)));
  yield* print(show(pick<Result<Flat, string>>(false, a, b)));
  yield* print(show(pair<Result<Flat, string>>(b, c)));
  yield* print(show(apply<Result<Flat, string>, List<Result<Flat, string>>>((x) => list<Result<Flat, string>>(x, x), a)));
  yield* print(show(twice<Result<Flat, string>>((x) => x, c)));
  return yield* print(show(pair<Result<Flat, string>>(a, b).map((x) => pick<Result<Flat, string>>(true, x, c))));
});
export const main: Main = all;
