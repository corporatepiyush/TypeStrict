// expect: `unknown` does not exist
const f = (a: unknown): Int => a + 1;
export const main: Main = print(f(1));
