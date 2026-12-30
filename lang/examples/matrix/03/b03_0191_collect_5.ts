export const main: Main = Do(function* () {
const os = list<Option<Int>>(none(), some(6), some(9), none(), some(6));
const rs = list<Result<Int, string>>(ok(2), ok(4), err("e2"), ok(6), ok(7));
  yield* print(show(somes(os)));
  yield* print(show(collect(rs)));
  yield* print(show(collect(rs.map((r) => r.map((v) => v * 2)))));
  yield* print(somes(os).len());
  yield* print(show(os));
  return yield* print(show(rs));
});
