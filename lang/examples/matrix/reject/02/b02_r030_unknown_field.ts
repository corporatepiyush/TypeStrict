// expect: `R` has no `zz`
type R = { a: Int; b: string };
const base: R = { a: 1, b: "x" };
export const main: Main = print(base.zz);
