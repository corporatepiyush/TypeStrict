const keep = (v: [boolean, Int]): [boolean, Int] => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep([false, 3]);
  const b = keep([false, 3]);
  const c = keep([true, 3]);
  yield* print(show(list<[boolean, Int]>(a, b, c)));
  yield* print(show(pick<[boolean, Int]>(true, a, b)));
  yield* print(show(pick<[boolean, Int]>(false, a, b)));
  yield* print(show(pair<[boolean, Int]>(b, c)));
  yield* print(show(apply<[boolean, Int], List<[boolean, Int]>>((x) => list<[boolean, Int]>(x, x), a)));
  yield* print(show(twice<[boolean, Int]>((x) => x, c)));
  return yield* print(show(pair<[boolean, Int]>(a, b).map((x) => pick<[boolean, Int]>(true, x, c))));
});
export const main: Main = all;
