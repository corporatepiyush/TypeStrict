const keep = (v: [Int, string]): [Int, string] => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep([3, "{}"]);
  const b = keep([-3, "é😀"]);
  const c = keep([3, "{}"]);
  yield* print(show(list<[Int, string]>(a, b, c)));
  yield* print(show(pick<[Int, string]>(true, a, b)));
  yield* print(show(pick<[Int, string]>(false, a, b)));
  yield* print(show(pair<[Int, string]>(b, c)));
  yield* print(show(apply<[Int, string], List<[Int, string]>>((x) => list<[Int, string]>(x, x), a)));
  yield* print(show(twice<[Int, string]>((x) => x, c)));
  return yield* print(show(pair<[Int, string]>(a, b).map((x) => pick<[Int, string]>(true, x, c))));
});
export const main: Main = all;
