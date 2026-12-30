import { parseInstant } from "std/time";
export const main: Main = Do(function* () {
  yield* print(show(parseInstant("1969-07-20T20:17:40-04:00").map((x) => x.iso())));
  return yield* print(show(parseInstant("1969-07-20T20:17:40-04:00").map((x) => x.epochMillis())));
});
