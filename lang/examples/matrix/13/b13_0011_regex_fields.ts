const date = regex("(?<year>\\d{4})-(?<month>\\d\\d)-(?<day>\\d\\d)");
const next = (s: string): Int => date.parse(s).map((d) => d.year * 10000 + d.month * 100 + d.day).orElse(-1);
export const main: Main = Do(function* () {
  yield* print(next("2026-12-28"));
  yield* print(next("no"));
  yield* print(next("2026-12-28 "));
  yield* print(date.find("on 1999-01-02.").map((d) => `${d.day}/${d.month}/${d.year}`).orElse("?"));
  return yield* print(list("2000-01-01", "x", "2001-02-03").map(next).sum());
});
