type Flat = { n: Int; s: string };
const keep = (v: Option<Flat>): Option<Flat> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(none<Flat>());
  const b = keep(some<Flat>({ n: -3, s: "back\\slash" }));
  const c = keep(none<Flat>());
  yield* print(show(list<Option<Flat>>(a, b, c)));
  yield* print(show(pick<Option<Flat>>(true, a, b)));
  yield* print(show(pick<Option<Flat>>(false, a, b)));
  yield* print(show(pair<Option<Flat>>(b, c)));
  yield* print(show(apply<Option<Flat>, List<Option<Flat>>>((x) => list<Option<Flat>>(x, x), a)));
  yield* print(show(twice<Option<Flat>>((x) => x, c)));
  return yield* print(show(pair<Option<Flat>>(a, b).map((x) => pick<Option<Flat>>(true, x, c))));
});
export const main: Main = all;
