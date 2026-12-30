// expect: `??` does not exist: nothing is null or undefined
const f = (o: Option<Int>): Int => o ?? 1;
export const main: Main = print(f(none()));
