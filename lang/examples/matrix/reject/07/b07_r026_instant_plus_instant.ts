// expect: expected `Duration`, but this is `Instant`
import { instantAt } from "std/time";
export const main: Main = print(instantAt(0).plus(instantAt(1)).iso());
