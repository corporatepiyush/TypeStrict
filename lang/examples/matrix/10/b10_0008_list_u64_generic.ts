const keep = (v: List<Integer<"u64">>): List<Integer<"u64">> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(list<Integer<"u64">>(9223372036854775808, 38));
  const b = keep(list<Integer<"u64">>(1, 18446744073709551615));
  const c = keep(list<Integer<"u64">>(9223372036854775808, 38));
  yield* print(show(list<List<Integer<"u64">>>(a, b, c)));
  yield* print(show(pick<List<Integer<"u64">>>(true, a, b)));
  yield* print(show(pick<List<Integer<"u64">>>(false, a, b)));
  yield* print(show(pair<List<Integer<"u64">>>(b, c)));
  yield* print(show(apply<List<Integer<"u64">>, List<List<Integer<"u64">>>>((x) => list<List<Integer<"u64">>>(x, x), a)));
  yield* print(show(twice<List<Integer<"u64">>>((x) => x, c)));
  return yield* print(show(pair<List<Integer<"u64">>>(a, b).map((x) => pick<List<Integer<"u64">>>(true, x, c))));
});
export const main: Main = all;
