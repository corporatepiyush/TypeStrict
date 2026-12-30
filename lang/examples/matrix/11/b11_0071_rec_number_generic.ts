type RcNumber = { x: number; k: Int };
const keep = (v: RcNumber): RcNumber => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ x: 1234567.5, k: 1 });
  const b = keep({ x: 0.0, k: 2 });
  const c = keep({ x: 0.125, k: 3 });
  yield* print(show(list<RcNumber>(a, b, c)));
  yield* print(show(pick<RcNumber>(true, a, b)));
  yield* print(show(pick<RcNumber>(false, a, b)));
  yield* print(show(pair<RcNumber>(b, c)));
  yield* print(show(apply<RcNumber, List<RcNumber>>((x) => list<RcNumber>(x, x), a)));
  yield* print(show(twice<RcNumber>((x) => x, c)));
  return yield* print(show(pair<RcNumber>(a, b).map((x) => pick<RcNumber>(true, x, c))));
});
export const main: Main = all;
