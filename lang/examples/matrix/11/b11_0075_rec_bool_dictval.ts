type RcBool = { x: boolean; k: Int };
const keep = (v: RcBool): RcBool => v;
const all = Do(function* () {
  const a = keep({ x: false, k: 3 });
  const b = keep({ x: false, k: 0 });
  const c = keep({ x: true, k: 3 });
  const dv = dict<Int, RcBool>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<RcBool>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<RcBool>(), (acc, _n, v) => acc.concat(list<RcBool>(v)))));
  return yield* print(dv === dict<Int, RcBool>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
