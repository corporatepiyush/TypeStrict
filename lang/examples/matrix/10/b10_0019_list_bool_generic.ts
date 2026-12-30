const keep = (v: List<boolean>): List<boolean> => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep(list<boolean>());
  const b = keep(list<boolean>(true));
  const c = keep(list<boolean>(false, true, false));
  yield* print(show(list<List<boolean>>(a, b, c)));
  yield* print(show(pick<List<boolean>>(true, a, b)));
  yield* print(show(pick<List<boolean>>(false, a, b)));
  yield* print(show(pair<List<boolean>>(b, c)));
  yield* print(show(apply<List<boolean>, List<List<boolean>>>((x) => list<List<boolean>>(x, x), a)));
  yield* print(show(twice<List<boolean>>((x) => x, c)));
  return yield* print(show(pair<List<boolean>>(a, b).map((x) => pick<List<boolean>>(true, x, c))));
});
export const main: Main = all;
