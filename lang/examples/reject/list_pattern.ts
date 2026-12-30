// expect: only a tuple is taken apart by position
const f = (xs: List<Int>): Int => { const [a] = xs; return a; };
export const main: Main = print(f(list(1)));
