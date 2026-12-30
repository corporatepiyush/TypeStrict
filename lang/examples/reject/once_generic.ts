// expect: may only be taken
const dup = <T>(x: T, f: (t: T) => Int): Int => f(x) + f(x);
const spend = (t: Once<Int>): Int => dup(t, (u) => u.take());
export const main: Main = print(spend(once(1)).show());
