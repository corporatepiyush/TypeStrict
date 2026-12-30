export const main: Main = Do(function* () {
const os = list<Option<Int>>(none(), some(3), some(5), none(), some(8), some(8), none());
const rs = list<Result<Int, string>>(ok(9), ok(2), ok(6), ok(9), err("e4"), ok(6), ok(8));
  yield* print(show(somes(os)));
  yield* print(show(collect(rs)));
  yield* print(show(collect(rs.map((r) => r.map((v) => v * 2)))));
  yield* print(somes(os).len());
  yield* print(show(os));
  return yield* print(show(rs));
});
