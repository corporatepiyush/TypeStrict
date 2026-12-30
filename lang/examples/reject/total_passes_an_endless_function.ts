// expect: which is recursive and does not
const spin = (n: Int): Int => spin(n);
const run = (h: (n: Int) => Int, n: Int): Total<Int> => h(n);
const f = (n: Int): Total<Int> => run(spin, n);
export const main: Main = print(f(1));
