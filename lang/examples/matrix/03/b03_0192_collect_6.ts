export const main: Main = Do(function* () {
const os = list<Option<Int>>(some(8), none(), some(6), some(4), none(), none());
const rs = list<Result<Int, string>>(ok(8), ok(5), ok(6), ok(0), ok(3), ok(5));
  yield* print(show(somes(os)));
  yield* print(show(collect(rs)));
  yield* print(show(collect(rs.map((r) => r.map((v) => v * 2)))));
  yield* print(somes(os).len());
  yield* print(show(os));
  return yield* print(show(rs));
});
