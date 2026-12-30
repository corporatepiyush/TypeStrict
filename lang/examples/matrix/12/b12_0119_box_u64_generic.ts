type Box<T> = { v: T; n: Int };
const keep = (v: Box<Integer<"u64">>): Box<Integer<"u64">> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ v: 18446744073709551615, n: 1 });
  const b = keep({ v: 18446744073709551615, n: 1 });
  const c = keep({ v: 18446744073709551615, n: 1 });
  yield* print(show(list<Box<Integer<"u64">>>(a, b, c)));
  yield* print(show(pick<Box<Integer<"u64">>>(true, a, b)));
  yield* print(show(pick<Box<Integer<"u64">>>(false, a, b)));
  yield* print(show(pair<Box<Integer<"u64">>>(b, c)));
  yield* print(show(apply<Box<Integer<"u64">>, List<Box<Integer<"u64">>>>((x) => list<Box<Integer<"u64">>>(x, x), a)));
  yield* print(show(twice<Box<Integer<"u64">>>((x) => x, c)));
  return yield* print(show(pair<Box<Integer<"u64">>>(a, b).map((x) => pick<Box<Integer<"u64">>>(true, x, c))));
});
export const main: Main = all;
