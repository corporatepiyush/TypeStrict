const keep = (v: Dict<Int, Byte>): Dict<Int, Byte> => v;
const all = Do(function* () {
  const a = keep(dict<Int, Byte>().set(15, 1).set(-1, 0));
  const b = keep(dict<Int, Byte>().set(5, 127));
  const c = keep(dict<Int, Byte>());
  const dv = dict<Int, Dict<Int, Byte>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Dict<Int, Byte>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Dict<Int, Byte>>(), (acc, _n, v) => acc.concat(list<Dict<Int, Byte>>(v)))));
  return yield* print(dv === dict<Int, Dict<Int, Byte>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
