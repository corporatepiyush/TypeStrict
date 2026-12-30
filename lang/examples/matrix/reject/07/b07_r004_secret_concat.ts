// expect: this operator needs two of the same kind (number or string), not `"key "` and `Secret<string>`
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = print("key " + k);
