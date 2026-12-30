type Box<T> = { v: T; n: Int };
const keep = (v: Box<[Int, string]>): Box<[Int, string]> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ v: [-1, "10"], n: 3 });
  const b = keep({ v: [-1, "a"], n: 2 });
  const c = keep({ v: [-2, "x y"], n: 1 });
  yield* print(show(list<Box<[Int, string]>>(a, b, c)));
  yield* print(show(pick<Box<[Int, string]>>(true, a, b)));
  yield* print(show(pick<Box<[Int, string]>>(false, a, b)));
  yield* print(show(pair<Box<[Int, string]>>(b, c)));
  yield* print(show(apply<Box<[Int, string]>, List<Box<[Int, string]>>>((x) => list<Box<[Int, string]>>(x, x), a)));
  yield* print(show(twice<Box<[Int, string]>>((x) => x, c)));
  return yield* print(show(pair<Box<[Int, string]>>(a, b).map((x) => pick<Box<[Int, string]>>(true, x, c))));
});
export const main: Main = all;
