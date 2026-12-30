// expect: `Record` is not declared. Nothing of JavaScript exists unless the library declares it
const f = (s: Record<string, Int>): Int => 1;
export const main: Main = print(f({}));
