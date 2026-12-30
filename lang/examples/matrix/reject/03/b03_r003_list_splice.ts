// expect: `List<Int>` has no `splice`
const f = (l: List<Int>): Int => l.splice(0, 1).len();
export const main: Main = print(f(list(1)));
