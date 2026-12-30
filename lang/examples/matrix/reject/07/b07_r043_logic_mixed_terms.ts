// expect: error:
import { same, num, word, solve } from "std/logic";
export const main: Main = print(show(solve(schema<Int>(), 1, 10, (x) => same(x, word("a")))));
