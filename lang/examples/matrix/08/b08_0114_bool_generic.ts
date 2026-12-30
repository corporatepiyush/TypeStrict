const keep = (v: boolean): boolean => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(true);
  const b = keep(false);
  const c = keep(true);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(show(pick<boolean>(true, a, b)));
  yield* print(show(pick<boolean>(false, a, b)));
  yield* print(show(pair<boolean>(b, c)));
  yield* print(show(apply((x: boolean): List<boolean> => list<boolean>(x, x), a)));
  yield* print(show(twice<boolean>((x) => x, c)));
  return yield* print(show(pair<boolean>(a, b).map((x) => pick<boolean>(true, x, c))));
});
export const main: Main = all;
