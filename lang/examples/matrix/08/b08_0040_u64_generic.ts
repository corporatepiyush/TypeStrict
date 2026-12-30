const keep = (v: Integer<"u64">): Integer<"u64"> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(9223372036854775808);
  const b = keep(0);
  const c = keep(9223372036854775808);
  yield* print(show(list<Integer<"u64">>(a, b, c)));
  yield* print(show(pick<Integer<"u64">>(true, a, b)));
  yield* print(show(pick<Integer<"u64">>(false, a, b)));
  yield* print(show(pair<Integer<"u64">>(b, c)));
  yield* print(show(apply((x: Integer<"u64">): List<Integer<"u64">> => list<Integer<"u64">>(x, x), a)));
  yield* print(show(twice<Integer<"u64">>((x) => x, c)));
  return yield* print(show(pair<Integer<"u64">>(a, b).map((x) => pick<Integer<"u64">>(true, x, c))));
});
export const main: Main = all;
