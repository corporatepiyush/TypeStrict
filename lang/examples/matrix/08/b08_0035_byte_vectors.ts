const keep = (v: Byte): Byte => v;
const all = Do(function* () {
  const a = keep(128);
  const b = keep(234);
  const c = keep(255);
  const vv = vec(a, b, c);
  yield* print(show(list<Byte>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Byte>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
