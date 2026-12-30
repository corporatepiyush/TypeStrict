// expect: needs two of the same kind
import { secret } from "std/secrets";
export const x = "key=" + secret("k");
