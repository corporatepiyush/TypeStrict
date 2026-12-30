// expect: these cannot be compared
import { secret } from "std/secrets";
const inner = <T>(a: T, b: T): boolean => some(a) === some(b);
const outer = <U>(a: U): boolean => inner(list(a), list(a));
export const main: Main = print(outer(secret("k")));
