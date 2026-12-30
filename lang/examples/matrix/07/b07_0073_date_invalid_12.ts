import { dateOf, parseDate } from "std/time";
export const main: Main = Do(function* () {
  yield* print(show(dateOf(2025, 2, 29).map((x) => x.iso())));
  return yield* print(show(parseDate("2025-02-29").map((x) => x.iso())));
});
