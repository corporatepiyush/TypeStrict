const keep = (v: Byte): Byte => v;
const all = Do(function* () {
  const a = keep(28);
  const b = keep(127);
  const c = keep(170);
  const dv = dict<Int, Byte>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Byte>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Byte>(), (acc, _n, v) => acc.concat(list<Byte>(v)))));
  return yield* print(dv === dict<Int, Byte>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
