// expect: has no order of its own
import { secret, Secret } from "std/secrets";
const a: Option<Secret<string>> = some(secret("a"));
export const main: Main = print(list(a, a).sorted().len());
