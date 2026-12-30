const keep = (v: [Bytes, Int]): [Bytes, Int] => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep([utf8("back\\slash"), 2]);
  const b = keep([utf8("bee"), 3]);
  const c = keep([utf8("back\\slash"), 3]);
  yield* print(show(list<[Bytes, Int]>(a, b, c)));
  yield* print(show(pick<[Bytes, Int]>(true, a, b)));
  yield* print(show(pick<[Bytes, Int]>(false, a, b)));
  yield* print(show(pair<[Bytes, Int]>(b, c)));
  yield* print(show(apply<[Bytes, Int], List<[Bytes, Int]>>((x) => list<[Bytes, Int]>(x, x), a)));
  yield* print(show(twice<[Bytes, Int]>((x) => x, c)));
  return yield* print(show(pair<[Bytes, Int]>(a, b).map((x) => pick<[Bytes, Int]>(true, x, c))));
});
export const main: Main = all;
