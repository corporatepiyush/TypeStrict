// Libraries are imported by name, and a name imported by two files is one.
import { instantAt, utc } from "std/time";
import { secret } from "std/secrets";
import { year, at } from "./lib/clock";
const today = "a program may use these names for itself";
export const main: Main = print(year(0), year(1700000000000), at(86400000).at(utc).day(), instantAt(0).at(utc).month(), today, secret("x").matches("x"));
