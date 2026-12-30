const keep = (v: number): number => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(0.0);
  const b = keep(-2.5);
  const c = keep(1000000000000000000000.000000);
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(pick<number>(true, a, b)));
  yield* print(show(pick<number>(false, a, b)));
  yield* print(show(pair<number>(b, c)));
  yield* print(show(apply((x: number): List<number> => list<number>(x, x), a)));
  yield* print(show(twice<number>((x) => x, c)));
  return yield* print(show(pair<number>(a, b).map((x) => pick<number>(true, x, c))));
});
export const main: Main = all;
