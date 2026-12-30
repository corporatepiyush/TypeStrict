type Word = "zz" | "aa" | "mm";
const keep = (v: Dict<Int, Word>): Dict<Int, Word> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(dict<Int, Word>().set(13, "mm"));
  const b = keep(dict<Int, Word>().set(16, "aa").set(3, "mm"));
  const c = keep(dict<Int, Word>().set(13, "aa"));
  yield* print(show(list<Dict<Int, Word>>(a, b, c)));
  yield* print(show(pick<Dict<Int, Word>>(true, a, b)));
  yield* print(show(pick<Dict<Int, Word>>(false, a, b)));
  yield* print(show(pair<Dict<Int, Word>>(b, c)));
  yield* print(show(apply<Dict<Int, Word>, List<Dict<Int, Word>>>((x) => list<Dict<Int, Word>>(x, x), a)));
  yield* print(show(twice<Dict<Int, Word>>((x) => x, c)));
  return yield* print(show(pair<Dict<Int, Word>>(a, b).map((x) => pick<Dict<Int, Word>>(true, x, c))));
});
export const main: Main = all;
