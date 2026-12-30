const keep = (v: number): number => v;
const all = Do(function* () {
  const a = keep(0.0);
  const b = keep(1000000000000000000000.000000);
  const c = keep(0.0);
  const dv = dict<Int, number>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<number>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<number>(), (acc, _n, v) => acc.concat(list<number>(v)))));
  return yield* print(dv === dict<Int, number>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
