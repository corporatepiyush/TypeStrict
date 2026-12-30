// expect: `+` works on two integers, two `number`s or two `string`s, not on `number` and `Quantity<{ m: 1
import { quantity } from "std/units";
export const main: Main = print(quantity("m", 1.0).value() + quantity("m", 1.0));
