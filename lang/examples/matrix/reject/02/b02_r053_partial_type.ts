// expect: `Partial` is not declared. Nothing of JavaScript exists unless the library declares it
type R = { a: Int };
const f = (s: Partial<R>): Int => 1;
export const main: Main = print(f({}));
