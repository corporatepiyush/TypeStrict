// expect: `typeof` on a value does not exist: the type is known
const f = (x: Int | string): string => typeof x;
export const main: Main = print(f(1));
