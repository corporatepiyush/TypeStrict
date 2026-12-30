type IntOrText = Int | string;
const keep = (v: List<IntOrText>): List<IntOrText> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(list<IntOrText>("back\\slash"));
  const b = keep(list<IntOrText>(-2, "x y"));
  const c = keep(list<IntOrText>());
  yield* print(show(list<List<IntOrText>>(a, b, c)));
  yield* print(show(pick<List<IntOrText>>(true, a, b)));
  yield* print(show(pick<List<IntOrText>>(false, a, b)));
  yield* print(show(pair<List<IntOrText>>(b, c)));
  yield* print(show(apply<List<IntOrText>, List<List<IntOrText>>>((x) => list<List<IntOrText>>(x, x), a)));
  yield* print(show(twice<List<IntOrText>>((x) => x, c)));
  return yield* print(show(pair<List<IntOrText>>(a, b).map((x) => pick<List<IntOrText>>(true, x, c))));
});
export const main: Main = all;
