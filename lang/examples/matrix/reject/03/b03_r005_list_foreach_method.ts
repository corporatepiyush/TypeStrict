// expect: `List<Int>` has no `forEach`
const f = (l: List<Int>): Int => { l.forEach((x) => x); return 1; };
export const main: Main = print(f(list(1)));
