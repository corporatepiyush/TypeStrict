type Flat = { n: Int; s: string };
const keep = (v: Flat): Flat => v;
const all = Do(function* () {
  const a = keep({ n: 1, s: "a" });
  const b = keep({ n: -2, s: "10" });
  const c = keep({ n: -2, s: "x y" });
  const dv = dict<Int, Flat>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Flat>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Flat>(), (acc, _n, v) => acc.concat(list<Flat>(v)))));
  return yield* print(dv === dict<Int, Flat>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
