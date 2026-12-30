import { today, currentTime, utc } from "std/time";
export const main: Main = Do(function* () {
const d = yield* today(utc);
const t = yield* currentTime();
  yield* print(d.year() >= 2025);
  yield* print(t.epochMillis() > 1700000000000);
  return yield* print(d.daysUntil(d));
});
