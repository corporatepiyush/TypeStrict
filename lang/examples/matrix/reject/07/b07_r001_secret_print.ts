// expect: `Secret<string>` cannot be printed
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print(k);
