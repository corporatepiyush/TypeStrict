const keep = (v: Result<Byte, string>): Result<Byte, string> => v;
const all = Do(function* () {
  const a = keep(err<string, Byte>("<a&b>"));
  const b = keep(ok<Byte, string>(26));
  const c = keep(err<string, Byte>("<a&b>"));
  const vv = vec(a, b, c);
  yield* print(show(list<Result<Byte, string>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Result<Byte, string>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
