import { parseInstant } from "std/time";
export const main: Main = Do(function* () {
  yield* print(show(parseInstant("2026-12-27T13:05:09+05:30").map((x) => x.iso())));
  return yield* print(show(parseInstant("2026-12-27T13:05:09+05:30").map((x) => x.epochMillis())));
});
