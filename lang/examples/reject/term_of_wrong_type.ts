// expect: expected `Term<string>`
import { Goal, Term, num, same } from "std/logic";
export const g = (x: Term<string>): Goal => same(x, num(1));
export const main: Main = print("x");
