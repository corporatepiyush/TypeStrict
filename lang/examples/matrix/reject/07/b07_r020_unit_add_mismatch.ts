// expect: the units differ: `s` where `m` is needed
import { quantity } from "std/units";
export const main: Main = print(quantity("m", 1.0).add(quantity("s", 1.0)).value());
