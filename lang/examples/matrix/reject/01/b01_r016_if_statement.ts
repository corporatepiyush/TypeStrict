// expect: `if` does not exist
const f = (a: Int): Int => { if (a > 0) { return 1; } return 2; };
export const main: Main = print(f(1));
