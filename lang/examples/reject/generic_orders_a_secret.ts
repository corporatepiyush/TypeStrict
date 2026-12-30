// expect: has no order of its own
import { secret } from "std/secrets";
const one = <T>(a: T): Int => list(a, a).unique().len();
export const main: Main = print(one(secret("k")));
