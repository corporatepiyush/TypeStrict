const keep = (v: Result<Int, string>): Result<Int, string> => v;
const all = Do(function* () {
  const a = keep(err<string, Int>("new\nline"));
  const b = keep(ok<Int, string>(0));
  const c = keep(err<string, Int>("bee"));
  const vv = vec(a, b, c);
  yield* print(show(list<Result<Int, string>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Result<Int, string>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
