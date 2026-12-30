// expect: is a computed function
const spin = (n: Int): Int => spin(n);
const id = <T>(x: T): T => x;
const hidden = id(spin);
export const f = (n: Int): Total<Int> => hidden(n);
export const main: Main = print("x");
