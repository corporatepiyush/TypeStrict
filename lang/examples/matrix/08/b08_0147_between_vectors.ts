const keep = (v: Between<0, 9>): Between<0, 9> => v;
const all = Do(function* () {
  const a = keep(8);
  const b = keep(7);
  const c = keep(9);
  const vv = vec(a, b, c);
  yield* print(show(list<Between<0, 9>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Between<0, 9>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
