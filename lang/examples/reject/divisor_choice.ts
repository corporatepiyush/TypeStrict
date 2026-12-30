// expect: zero is not allowed here
export const f = (b: boolean): Int => (10) / (b ? 1 : 0);
export const main: Main = print(f(true).show());
