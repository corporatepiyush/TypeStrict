const keep = (v: Bytes): Bytes => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(utf8("10"));
  const b = keep(utf8("é😀"));
  const c = keep(utf8("10"));
  yield* print(show(list<Bytes>(a, b, c)));
  yield* print(show(pick<Bytes>(true, a, b)));
  yield* print(show(pick<Bytes>(false, a, b)));
  yield* print(show(pair<Bytes>(b, c)));
  yield* print(show(apply<Bytes, List<Bytes>>((x) => list<Bytes>(x, x), a)));
  yield* print(show(twice<Bytes>((x) => x, c)));
  return yield* print(show(pair<Bytes>(a, b).map((x) => pick<Bytes>(true, x, c))));
});
export const main: Main = all;
