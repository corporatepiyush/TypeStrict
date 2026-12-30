const keep = (v: Dict<Int, boolean>): Dict<Int, boolean> => v;
const all = Do(function* () {
  const a = keep(dict<Int, boolean>());
  const b = keep(dict<Int, boolean>().set(16, true).set(12, true));
  const c = keep(dict<Int, boolean>());
  const dv = dict<Int, Dict<Int, boolean>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Dict<Int, boolean>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Dict<Int, boolean>>(), (acc, _n, v) => acc.concat(list<Dict<Int, boolean>>(v)))));
  return yield* print(dv === dict<Int, Dict<Int, boolean>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
