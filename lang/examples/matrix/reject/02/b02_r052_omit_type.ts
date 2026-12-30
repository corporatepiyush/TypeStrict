// expect: `Omit` is not declared. Nothing of JavaScript exists unless the library declares it
type R = { a: Int; b: Int };
type S = Omit<R, "a">;
const f = (s: S): Int => s.b;
export const main: Main = print(f({ b: 1 }));
