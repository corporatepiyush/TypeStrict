// expect: `List<Int>` has no `push`
const f = (l: List<Int>): Int => l.push(2);
export const main: Main = print(f(list(1)));
