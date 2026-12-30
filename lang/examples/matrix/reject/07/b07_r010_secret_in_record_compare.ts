// expect: error:
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print({ key: k } === { key: k });
