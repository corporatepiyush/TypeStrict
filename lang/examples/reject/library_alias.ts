// expect: a library's names are imported as they are
import { utc as zone } from "std/time";
export const main: Main = print(text(zone === zone));
