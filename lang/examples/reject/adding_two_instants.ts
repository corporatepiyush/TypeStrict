// expect: expected `Duration`, but this is `Instant`
import { Instant } from "std/time";
export const f = (a: Instant, b: Instant): Instant => a.plus(b);
export const main: Main = print("x");
