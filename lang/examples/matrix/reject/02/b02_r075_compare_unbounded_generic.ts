// expect: these cannot be compared: a value that may hold a function has no equality
const f = <T>(a: T, b: T): boolean => a === b;
export const main: Main = print(f(1, 2));
