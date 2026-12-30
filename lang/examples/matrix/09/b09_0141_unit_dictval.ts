const keep = (v: Unit): Unit => v;
const all = Do(function* () {
  const a = keep(unit);
  const b = keep(unit);
  const c = keep(unit);
  const dv = dict<Int, Unit>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Unit>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Unit>(), (acc, _n, v) => acc.concat(list<Unit>(v)))));
  return yield* print(dv === dict<Int, Unit>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
