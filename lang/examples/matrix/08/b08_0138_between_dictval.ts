const keep = (v: Between<0, 9>): Between<0, 9> => v;
const all = Do(function* () {
  const a = keep(0);
  const b = keep(4);
  const c = keep(4);
  const dv = dict<Int, Between<0, 9>>().set(2, a).set(1, b).set(3, c);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(dv));
  yield* print(show(dv.get(2)));
  yield* print(show(dv.get(9)));
  yield* print(show(dv.remove(2)));
  yield* print(show(dv.set(2, c).get(2)));
  yield* print(show(dv.keys().map((n) => dv.get(n))));
  yield* print(show(dv.fold(list<Between<0, 9>>(), (acc, _n, v) => acc.concat(list<Between<0, 9>>(v)))));
  return yield* print(dv === dict<Int, Between<0, 9>>().set(1, b).set(2, a).set(3, c));
});
export const main: Main = all;
