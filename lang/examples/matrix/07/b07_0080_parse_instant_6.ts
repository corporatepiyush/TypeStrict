import { parseInstant } from "std/time";
export const main: Main = Do(function* () {
  yield* print(show(parseInstant("junk").map((x) => x.iso())));
  return yield* print(show(parseInstant("junk").map((x) => x.epochMillis())));
});
