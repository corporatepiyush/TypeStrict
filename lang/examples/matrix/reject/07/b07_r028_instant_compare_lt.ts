// expect: this operator needs two of the same kind (number or string), not `Instant` and `Instant`
import { instantAt } from "std/time";
export const main: Main = print(instantAt(0) < instantAt(1));
