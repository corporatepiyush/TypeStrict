const keep = (v: boolean): boolean => v;
const all = Do(function* () {
  const a = keep(false);
  const b = keep(true);
  const c = keep(false);
  const dv = dict<Int, boolean>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<boolean>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<boolean>(), (acc, _n, v) => acc.concat(list<boolean>(v)))));
  return yield* print(dv === dict<Int, boolean>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
