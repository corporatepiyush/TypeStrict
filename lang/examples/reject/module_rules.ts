// expect: only `const` exists
import { bad } from "./lib/mutable";
export const main: Main = print(bad(1).show());
