// expect: expected `string`, but this is `Secret<string>`
import { secret } from "std/secrets";
const k = secret("token");
const f = (s: string): Int => s.length();
export const main: Main = print(f(k));
