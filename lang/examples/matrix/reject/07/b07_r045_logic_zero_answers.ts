// expect: zero is not allowed here
import { same, num, solve } from "std/logic";
export const main: Main = print(show(solve(schema<Int>(), 0, 10, (x) => same(x, num(1)))));
