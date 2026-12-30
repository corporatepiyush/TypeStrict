// expect: wrong number of arguments: this takes 1, and 0 were given
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print(k.reveal());
