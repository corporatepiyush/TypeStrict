// expect: the comma operator does not exist
const f = (x: Int): Int => (x, 2);
export const main: Main = print(f(1));
