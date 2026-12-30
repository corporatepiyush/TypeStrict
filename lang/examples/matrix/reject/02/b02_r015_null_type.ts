// expect: `null` does not exist
const f = (x: Int | null): Int => 1;
export const main: Main = print(f(1));
