// expect: the field `b` is missing: `R` needs it
type R = { a: Int; b: string };
const f = (r: R): Int => r.a;
export const main: Main = print(f({ a: 1 }));
