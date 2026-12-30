const keep = (v: Integer<"i8">): Integer<"i8"> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(-1);
  const b = keep(-1);
  const c = keep(-128);
  yield* print(show(list<Integer<"i8">>(a, b, c)));
  yield* print(show(pick<Integer<"i8">>(true, a, b)));
  yield* print(show(pick<Integer<"i8">>(false, a, b)));
  yield* print(show(pair<Integer<"i8">>(b, c)));
  yield* print(show(apply((x: Integer<"i8">): List<Integer<"i8">> => list<Integer<"i8">>(x, x), a)));
  yield* print(show(twice<Integer<"i8">>((x) => x, c)));
  return yield* print(show(pair<Integer<"i8">>(a, b).map((x) => pick<Integer<"i8">>(true, x, c))));
});
export const main: Main = all;
