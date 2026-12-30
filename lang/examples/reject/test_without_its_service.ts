// expect: Uses<"Clock"
import { testing, expect } from "std/testing";

const clock = service<Int, "Clock">("Clock");

export const needs = testing("needs a service", Do(function* () {
  const at = yield* clock.use;
  return expect(at, 1);
}));
