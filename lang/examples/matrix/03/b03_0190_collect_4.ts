export const main: Main = Do(function* () {
const os = list<Option<Int>>(some(0), some(6), some(0), none());
const rs = list<Result<Int, string>>(ok(2), ok(1), ok(4), ok(1));
  yield* print(show(somes(os)));
  yield* print(show(collect(rs)));
  yield* print(show(collect(rs.map((r) => r.map((v) => v * 2)))));
  yield* print(somes(os).len());
  yield* print(show(os));
  return yield* print(show(rs));
});
