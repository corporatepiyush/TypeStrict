// expect: there is no index operator
const f = (d: Dict<Int, Int>): Int => d[0];
export const main: Main = print(f(dict<Int, Int>()));
