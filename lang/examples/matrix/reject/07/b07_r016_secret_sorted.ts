// expect: a `List<Secret<string>>` has no order of its own
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print(list(k, k).sorted().len());
