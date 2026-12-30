// expect: write the text itself here
import { quantity } from "std/units";
const f = (u: string): number => quantity(u, 1.0).value();
export const main: Main = print(f("m"));
