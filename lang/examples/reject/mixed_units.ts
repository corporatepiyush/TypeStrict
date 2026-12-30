// expect: the units differ: `s` where `m` is needed
import { quantity } from "std/units";
export const x = quantity("m", 1).add(quantity("s", 1));
