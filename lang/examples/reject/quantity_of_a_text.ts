// expect: a quantity's type says its dimensions
import { quantity, Quantity } from "std/units";
const metre = (): Quantity<"m"> => quantity("m", 1.0);
export const main: Main = print(metre().value());
