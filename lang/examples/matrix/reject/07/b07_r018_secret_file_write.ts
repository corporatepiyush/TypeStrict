// expect: expected `string`, but this is `Secret<string>`
import { secret } from "std/secrets";
const k = secret("token");
export const main: Main = writing("a", (f) => f.write(k)).recover((e) => print(e.tag));
