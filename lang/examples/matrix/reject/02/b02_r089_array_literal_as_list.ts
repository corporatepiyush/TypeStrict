// expect: error:
const f = (l: List<Int>): Int => l.len();
export const main: Main = print(f([1, 2, 3]));
