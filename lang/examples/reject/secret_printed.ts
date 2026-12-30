// expect: `Secret<string>` cannot be printed; a secret is shown only through `reveal("why")`
import { secret } from "std/secrets";
export const main: Main = print(secret("k"));
