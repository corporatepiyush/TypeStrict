const keep = (v: string): string => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep("B");
  const b = keep("日本");
  const c = keep("<a&b>");
  yield* print(show(list<string>(a, b, c)));
  yield* print(show(pick<string>(true, a, b)));
  yield* print(show(pick<string>(false, a, b)));
  yield* print(show(pair<string>(b, c)));
  yield* print(show(apply((x: string): List<string> => list<string>(x, x), a)));
  yield* print(show(twice<string>((x) => x, c)));
  return yield* print(show(pair<string>(a, b).map((x) => pick<string>(true, x, c))));
});
export const main: Main = all;
