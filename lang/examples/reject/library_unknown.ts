// expect: there is no library `std/clock`
import { now_ } from "std/clock";
export const main: Main = print(now_);
