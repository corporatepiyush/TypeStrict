// expect: write the text itself here
import { Quantity, quantity } from "std/units";
const q = (u: string): Quantity<string> => quantity(u, 1);
export const main: Main = print(q("m").value());
