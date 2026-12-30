// expect: only data can be shown: this holds a function, a secret or a handle
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print(show({ key: k }));
