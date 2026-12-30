// expect: `Option<Int>` has no `value`
const f = (o: Option<Int>): Int => o.value;
export const main: Main = print(f(some(1)));
