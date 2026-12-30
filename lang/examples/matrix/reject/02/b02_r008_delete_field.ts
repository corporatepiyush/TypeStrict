// expect: `delete` does not exist: values never change
type R = { a: Int; b: string };
const base: R = { a: 1, b: "x" };
const f = (r: R): boolean => delete r.a;
export const main: Main = print(f(base));
