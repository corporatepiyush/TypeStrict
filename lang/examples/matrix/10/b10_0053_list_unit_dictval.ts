const keep = (v: List<Unit>): List<Unit> => v;
const all = Do(function* () {
  const a = keep(list<Unit>(unit, unit));
  const b = keep(list<Unit>(unit, unit));
  const c = keep(list<Unit>(unit));
  const dv = dict<Int, List<Unit>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<List<Unit>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<List<Unit>>(), (acc, _n, v) => acc.concat(list<List<Unit>>(v)))));
  return yield* print(dv === dict<Int, List<Unit>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
