const keep = (v: Result<Int, Unit>): Result<Int, Unit> => v;
const all = Do(function* () {
  const a = keep(ok<Int, Unit>(9));
  const b = keep(ok<Int, Unit>(8));
  const c = keep(err<Unit, Int>(unit));
  const vv = vec(a, b, c);
  yield* print(show(list<Result<Int, Unit>>(a, b, c)));
  yield* print(show(vv.toList()));
  yield* print(show(vv.map((v) => list<Result<Int, Unit>>(v)).toList()));
  yield* print(show(vv.zip(vv).map((z) => z.second).toList()));
  yield* print(show(vv.nth<1>(1)));
  yield* print(show(vv.check(2).map((i) => vv.get(i))));
  yield* print(show(vv.check(3)));
  return yield* print(show(vv));
});
export const main: Main = all;
