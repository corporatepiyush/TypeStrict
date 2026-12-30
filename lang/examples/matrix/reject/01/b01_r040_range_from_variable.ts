// expect: `Int` is not known to lie between 1 and 64
const f = (n: Int): Int => g(n);
const g = (w: Between<1, 64>): Int => w;
export const main: Main = print(f(3));
