// expect: a template takes text, numbers, booleans and what has `.show()`, not `Secret<string>`
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print(`key ${k}`);
