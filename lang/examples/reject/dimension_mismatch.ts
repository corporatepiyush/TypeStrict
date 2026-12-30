// expect: the units differ: `a·b^-1·c^-1` where `a·b^-1·c` is needed
import { quantity } from "std/units";
const a = quantity("a", 8);
const b = quantity("b", 4);
const c = quantity("c", 2);
export const x = a.per(b.per(c)).add(a.per(b).per(c)).value();
