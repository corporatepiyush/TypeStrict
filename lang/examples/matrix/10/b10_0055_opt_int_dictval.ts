const keep = (v: Option<Int>): Option<Int> => v;
const all = Do(function* () {
  const a = keep(none<Int>());
  const b = keep(some<Int>(9));
  const c = keep(some<Int>(2));
  const dv = dict<Int, Option<Int>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Option<Int>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Option<Int>>(), (acc, _n, v) => acc.concat(list<Option<Int>>(v)))));
  return yield* print(dv === dict<Int, Option<Int>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
