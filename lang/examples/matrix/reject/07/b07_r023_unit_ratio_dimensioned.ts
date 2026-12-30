// expect: the units differ: `m` where `no unit` is needed
import { quantity, ratio } from "std/units";
export const main: Main = print(ratio(quantity("m", 1.0)));
