// expect: the index Int is not inside this vector
const f = (i: Int): Int => vec(1, 2).nth(i);
export const main: Main = print(f(0));
