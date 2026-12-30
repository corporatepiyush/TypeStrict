const keep = (v: Option<Byte>): Option<Byte> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(none<Byte>());
  const b = keep(none<Byte>());
  const c = keep(none<Byte>());
  yield* print(show(list<Option<Byte>>(a, b, c)));
  yield* print(show(pick<Option<Byte>>(true, a, b)));
  yield* print(show(pick<Option<Byte>>(false, a, b)));
  yield* print(show(pair<Option<Byte>>(b, c)));
  yield* print(show(apply<Option<Byte>, List<Option<Byte>>>((x) => list<Option<Byte>>(x, x), a)));
  yield* print(show(twice<Option<Byte>>((x) => x, c)));
  return yield* print(show(pair<Option<Byte>>(a, b).map((x) => pick<Option<Byte>>(true, x, c))));
});
export const main: Main = all;
