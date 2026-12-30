// expect: there is no index operator
const f = (l: List<Int>): Int => l[0];
export const main: Main = print(f(list(1)));
