const keep = (v: Option<Between<0, 9>>): Option<Between<0, 9>> => v;
const all = Do(function* () {
  const a = keep(some<Between<0, 9>>(9));
  const b = keep(none<Between<0, 9>>());
  const c = keep(some<Between<0, 9>>(3));
  const vv = vec(a, b, c);
  yield* print(show(list<Option<Between<0, 9>>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Option<Between<0, 9>>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
