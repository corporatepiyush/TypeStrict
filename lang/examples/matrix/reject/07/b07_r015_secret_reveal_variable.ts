// expect: error:
import { secret } from "std/secrets";
const k = secret("token");
const f = (why: string): string => k.reveal(why);
export const main: Main = print(f("x"));
