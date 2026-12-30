// expect: cannot import each other
import { step } from "./lib/cycle_a";
export const main: Main = print(step(1).show());
