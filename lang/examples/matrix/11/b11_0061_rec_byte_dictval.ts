type RcByte = { x: Byte; k: Int };
const keep = (v: RcByte): RcByte => v;
const all = Do(function* () {
  const a = keep({ x: 86, k: 2 });
  const b = keep({ x: 127, k: 0 });
  const c = keep({ x: 86, k: 2 });
  const dv = dict<Int, RcByte>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<RcByte>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<RcByte>(), (acc, _n, v) => acc.concat(list<RcByte>(v)))));
  return yield* print(dv === dict<Int, RcByte>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
