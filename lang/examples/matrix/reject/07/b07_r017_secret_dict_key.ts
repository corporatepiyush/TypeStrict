// expect: a `Secret[string]` has no order of its own
import { Secret } from "std/secrets";
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print(dict<Secret<string>, Int>().set(k, 1).size());
