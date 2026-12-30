type Box<T> = { v: T; n: Int };
const keep = (v: Box<Integer<"i8">>): Box<Integer<"i8">> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ v: 4, n: 1 });
  const b = keep({ v: -128, n: 2 });
  const c = keep({ v: -5, n: 1 });
  yield* print(show(list<Box<Integer<"i8">>>(a, b, c)));
  yield* print(show(pick<Box<Integer<"i8">>>(true, a, b)));
  yield* print(show(pick<Box<Integer<"i8">>>(false, a, b)));
  yield* print(show(pair<Box<Integer<"i8">>>(b, c)));
  yield* print(show(apply<Box<Integer<"i8">>, List<Box<Integer<"i8">>>>((x) => list<Box<Integer<"i8">>>(x, x), a)));
  yield* print(show(twice<Box<Integer<"i8">>>((x) => x, c)));
  return yield* print(show(pair<Box<Integer<"i8">>>(a, b).map((x) => pick<Box<Integer<"i8">>>(true, x, c))));
});
export const main: Main = all;
