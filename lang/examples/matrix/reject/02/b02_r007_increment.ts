// expect: `++` and `--` do not exist: values never change
const f = (n: Int): Int => { n++; return n; };
export const main: Main = print(f(1));
