// expect: assignment does not exist: values never change
const f = (n: Int): Int => { n += 1; return n; };
export const main: Main = print(f(1));
