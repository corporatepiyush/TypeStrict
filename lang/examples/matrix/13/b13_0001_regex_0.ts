const re = regex("(?<year>\\d{4})-(?<month>\\d\\d)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("2026-12")));
  yield* print(show(re.find("2026-12")));
  yield* print(show(re.parse("2026-1")));
  yield* print(show(re.find("2026-1")));
  yield* print(show(re.parse("x2026-12")));
  yield* print(show(re.find("x2026-12")));
  yield* print(show(re.parse("2026-12y")));
  yield* print(show(re.find("2026-12y")));
  yield* print(show(re.parse("")));
  yield* print(show(re.find("")));
  yield* print(show(re.parse("0001-00 then 2000-01")));
  return yield* print(show(re.find("0001-00 then 2000-01")));
});
