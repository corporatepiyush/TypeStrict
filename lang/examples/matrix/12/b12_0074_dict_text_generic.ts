const keep = (v: Dict<Int, string>): Dict<Int, string> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(dict<Int, string>().set(12, "a").set(2, "9"));
  const b = keep(dict<Int, string>().set(18, "日本").set(15, "9").set(2, "q\"uote"));
  const c = keep(dict<Int, string>().set(17, "").set(6, "back\\slash").set(3, "q\"uote"));
  yield* print(show(list<Dict<Int, string>>(a, b, c)));
  yield* print(show(pick<Dict<Int, string>>(true, a, b)));
  yield* print(show(pick<Dict<Int, string>>(false, a, b)));
  yield* print(show(pair<Dict<Int, string>>(b, c)));
  yield* print(show(apply<Dict<Int, string>, List<Dict<Int, string>>>((x) => list<Dict<Int, string>>(x, x), a)));
  yield* print(show(twice<Dict<Int, string>>((x) => x, c)));
  return yield* print(show(pair<Dict<Int, string>>(a, b).map((x) => pick<Dict<Int, string>>(true, x, c))));
});
export const main: Main = all;
