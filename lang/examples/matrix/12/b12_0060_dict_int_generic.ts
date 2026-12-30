const keep = (v: Dict<Int, Int>): Dict<Int, Int> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(dict<Int, Int>());
  const b = keep(dict<Int, Int>().set(10, 4294967296).set(6, 7));
  const c = keep(dict<Int, Int>().set(11, 1));
  yield* print(show(list<Dict<Int, Int>>(a, b, c)));
  yield* print(show(pick<Dict<Int, Int>>(true, a, b)));
  yield* print(show(pick<Dict<Int, Int>>(false, a, b)));
  yield* print(show(pair<Dict<Int, Int>>(b, c)));
  yield* print(show(apply<Dict<Int, Int>, List<Dict<Int, Int>>>((x) => list<Dict<Int, Int>>(x, x), a)));
  yield* print(show(twice<Dict<Int, Int>>((x) => x, c)));
  return yield* print(show(pair<Dict<Int, Int>>(a, b).map((x) => pick<Dict<Int, Int>>(true, x, c))));
});
export const main: Main = all;
