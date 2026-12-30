// expect: expected `Schema<Int>`, but this is `Schema<string>` (inside them, `string` is not `Int`)
import { same, num, holds, solve } from "std/logic";
export const main: Main = print(show(solve(schema<Int>(), 1, 10, (x) => holds(x, schema<string>(), (s) => true))));
