const keep = (v: Byte): Byte => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(127);
  const b = keep(0);
  const c = keep(0);
  yield* print(show(list<Byte>(a, b, c)));
  yield* print(show(pick<Byte>(true, a, b)));
  yield* print(show(pick<Byte>(false, a, b)));
  yield* print(show(pair<Byte>(b, c)));
  yield* print(show(apply((x: Byte): List<Byte> => list<Byte>(x, x), a)));
  yield* print(show(twice<Byte>((x) => x, c)));
  return yield* print(show(pair<Byte>(a, b).map((x) => pick<Byte>(true, x, c))));
});
export const main: Main = all;
