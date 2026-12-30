type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const pick = <A>(first: boolean, x: A, y: A): A => first ? x : y;
const pair = <A>(x: A, y: A): List<A> => list(x, y);
const apply = <A, B>(f: (x: A) => B, x: A): B => f(x);
const twice = <A>(f: (x: A) => A, x: A): A => f(f(x));
const all = Do(function* () {
  const a = keep({ tag: "num", n: -3 });
  const b = keep({ tag: "num", n: -2 });
  const c = keep({ tag: "str", s: "<a&b>" });
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(pick<Un>(true, a, b)));
  yield* print(show(pick<Un>(false, a, b)));
  yield* print(show(pair<Un>(b, c)));
  yield* print(show(apply((x: Un): List<Un> => list<Un>(x, x), a)));
  yield* print(show(twice<Un>((x) => x, c)));
  return yield* print(show(pair<Un>(a, b).map((x) => pick<Un>(true, x, c))));
});
export const main: Main = all;
