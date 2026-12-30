type IntOrText = Int | string;
const keep = (v: IntOrText): IntOrText => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(-1);
  const b = keep("x y");
  const c = keep("tab\t!");
  yield* print(show(list<IntOrText>(a, b, c)));
  yield* print(show(pick<IntOrText>(true, a, b)));
  yield* print(show(pick<IntOrText>(false, a, b)));
  yield* print(show(pair<IntOrText>(b, c)));
  yield* print(show(apply<IntOrText, List<IntOrText>>((x) => list<IntOrText>(x, x), a)));
  yield* print(show(twice<IntOrText>((x) => x, c)));
  return yield* print(show(pair<IntOrText>(a, b).map((x) => pick<IntOrText>(true, x, c))));
});
export const main: Main = all;
