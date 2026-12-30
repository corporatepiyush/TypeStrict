import { parseInstant } from "std/time";
export const main: Main = Do(function* () {
  yield* print(show(parseInstant("2026-13-01T00:00:00Z").map((x) => x.iso())));
  return yield* print(show(parseInstant("2026-13-01T00:00:00Z").map((x) => x.epochMillis())));
});
