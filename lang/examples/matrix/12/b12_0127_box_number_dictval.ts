type Box<T> = { v: T; n: Int };
const keep = (v: Box<number>): Box<number> => v;
const all = Do(function* () {
  const a = keep({ v: 1000000000000000000000.000000, n: 2 });
  const b = keep({ v: 0.125, n: 3 });
  const c = keep({ v: 1000000000000000000000.000000, n: 2 });
  const dv = dict<Int, Box<number>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Box<number>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Box<number>>(), (acc, _n, v) => acc.concat(list<Box<number>>(v)))));
  return yield* print(dv === dict<Int, Box<number>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
