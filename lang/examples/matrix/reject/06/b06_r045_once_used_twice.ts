// expect: `o` must be used exactly once, and is used 2 times
const f = (o: Once<Int>): Int => o.take() + o.take();
export const main: Main = print(f(once(1)));
