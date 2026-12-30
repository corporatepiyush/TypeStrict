// expect: these cannot be compared: a value that may hold a function has no equality
const f = (g: (x: Int) => Int): boolean => g === g;
export const main: Main = print(f((x: Int): Int => x));
