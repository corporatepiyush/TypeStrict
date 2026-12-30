type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ n: 1, s: "q\"uote" });
  const b = keep({ n: 1, s: "é😀" });
  const c = keep({ n: 1, s: "q\"uote" });
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(pick<Flat>(true, a, b)));
  yield* print(show(pick<Flat>(false, a, b)));
  yield* print(show(pair<Flat>(b, c)));
  yield* print(show(apply((x: Flat): List<Flat> => list<Flat>(x, x), a)));
  yield* print(show(twice<Flat>((x) => x, c)));
  return yield* print(show(pair<Flat>(a, b).map((x) => pick<Flat>(true, x, c))));
});
export const main: Main = all;
