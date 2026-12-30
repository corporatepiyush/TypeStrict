const keep = (v: Result<Int, Bytes>): Result<Int, Bytes> => v;
const all = Do(function* () {
  const a = keep(err<Bytes, Int>(utf8("B")));
  const b = keep(ok<Int, Bytes>(0));
  const c = keep(ok<Int, Bytes>(0));
  yield* print(show(list<Result<Int, Bytes>>(a, b, c)));
  yield* print(show(a));
  yield* print(show(list<Result<Int, Bytes>>(a, b, c)));
  yield* print(show(some<Result<Int, Bytes>>(a)));
  return yield* print(show({ one: b }));
});
export const main: Main = all;
