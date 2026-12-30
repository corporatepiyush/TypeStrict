type Un = { tag: "num"; n: Int } | { tag: "str"; s: string } | { tag: "nil" };
const keep = (v: Un): Un => v;
const all = Do(function* () {
  const a = keep({ tag: "str", s: "tab\t!" });
  const b = keep({ tag: "num", n: 3 });
  const c = keep({ tag: "num", n: -2 });
  const dv = dict<Int, Un>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Un>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Un>(), (acc, _n, v) => acc.concat(list<Un>(v)))));
  return yield* print(dv === dict<Int, Un>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
