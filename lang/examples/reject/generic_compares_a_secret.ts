// expect: cannot be compared
import { secret } from "std/secrets";
const s = <T>(x: T, y: T): boolean => some(x) === some(y);
export const main: Main = print(s(secret("abc"), secret("abc")));
