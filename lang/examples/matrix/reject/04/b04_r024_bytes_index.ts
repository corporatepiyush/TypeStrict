// expect: there is no index operator
const f = (b: Bytes): Int => b[0];
export const main: Main = print(f(noBytes));
