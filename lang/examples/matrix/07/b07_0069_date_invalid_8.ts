import { dateOf, parseDate } from "std/time";
export const main: Main = Do(function* () {
  yield* print(show(dateOf(2026, 2, 30).map((x) => x.iso())));
  return yield* print(show(parseDate("2026-02-30").map((x) => x.iso())));
});
