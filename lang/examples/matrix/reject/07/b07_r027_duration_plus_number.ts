// expect: a number cannot stand for `Duration`: build one the way that type is built
import { millisOf } from "std/time";
export const main: Main = print(millisOf(1).plus(1).millis());
