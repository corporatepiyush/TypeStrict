// expect: `Secret<string>` has no `length`
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print(k.length());
