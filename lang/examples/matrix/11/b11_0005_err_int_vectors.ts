const keep = (v: Result<Int, Int>): Result<Int, Int> => v;
const all = Do(function* () {
  const a = keep(err<Int, Int>(-7));
  const b = keep(err<Int, Int>(-7));
  const c = keep(ok<Int, Int>(9));
  const vv = vec(a, b, c);
  yield* print(show(list<Result<Int, Int>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Result<Int, Int>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
