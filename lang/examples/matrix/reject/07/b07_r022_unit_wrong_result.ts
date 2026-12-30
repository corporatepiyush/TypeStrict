// expect: the units differ: `m` where `s` is needed
import { quantity, Quantity } from "std/units";
const f = (d: Quantity<{ readonly m: 1 }>): Quantity<{ readonly s: 1 }> => d;
export const main: Main = print(f(quantity("m", 1.0)).value());
