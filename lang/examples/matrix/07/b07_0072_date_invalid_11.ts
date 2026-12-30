import { dateOf, parseDate } from "std/time";
export const main: Main = Do(function* () {
  yield* print(show(dateOf(2026, 4, 31).map((x) => x.iso())));
  return yield* print(show(parseDate("2026-04-31").map((x) => x.iso())));
});
