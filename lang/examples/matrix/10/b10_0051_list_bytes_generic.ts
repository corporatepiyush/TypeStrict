const keep = (v: List<Bytes>): List<Bytes> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(list<Bytes>(utf8(""), utf8("new\nline")));
  const b = keep(list<Bytes>(utf8("bee"), utf8("tab\t!"), utf8("9")));
  const c = keep(list<Bytes>(utf8("{}"), utf8("bee"), utf8("bee")));
  yield* print(show(list<List<Bytes>>(a, b, c)));
  yield* print(show(pick<List<Bytes>>(true, a, b)));
  yield* print(show(pick<List<Bytes>>(false, a, b)));
  yield* print(show(pair<List<Bytes>>(b, c)));
  yield* print(show(apply<List<Bytes>, List<List<Bytes>>>((x) => list<List<Bytes>>(x, x), a)));
  yield* print(show(twice<List<Bytes>>((x) => x, c)));
  return yield* print(show(pair<List<Bytes>>(a, b).map((x) => pick<List<Bytes>>(true, x, c))));
});
export const main: Main = all;
