// expect: these cannot be compared
import { secret, Secret } from "std/secrets";
const box = (s: string): Result<Int, Secret<string>> => err(secret(s));
export const main: Main = print(box("a") === box("b"));
