export const main: Main = Do(function* () {
const os = list<Option<Int>>(some(3), none());
const rs = list<Result<Int, string>>(ok(0), ok(2));
  yield* print(show(somes(os)));
  yield* print(show(collect(rs)));
  yield* print(show(collect(rs.map((r) => r.map((v) => v * 2)))));
  yield* print(somes(os).len());
  yield* print(show(os));
  return yield* print(show(rs));
});
