// expect: loops do not exist
const f = (l: List<Int>): Int => { for (const x of l) { return x; } return 0; };
export const main: Main = print(f(list(1)));
