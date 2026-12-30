// expect: `o` must be used exactly once, and is used 0 times
const f = (o: Once<Int>): Int => 1;
export const main: Main = print(f(once(1)));
