// expect: one literal is required
import { Quantity, quantity } from "std/units";
export const pick = (b: boolean): Quantity<{ m: 1 }> => quantity(b ? "m" : "s", 1);
export const main: Main = print("x");
