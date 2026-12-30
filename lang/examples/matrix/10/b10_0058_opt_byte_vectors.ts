const keep = (v: Option<Byte>): Option<Byte> => v;
const all = Do(function* () {
  const a = keep(some<Byte>(0));
  const b = keep(some<Byte>(1));
  const c = keep(some<Byte>(127));
  const vv = vec(a, b, c);
  yield* print(show(list<Option<Byte>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Option<Byte>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
