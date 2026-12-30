// expect: loops do not exist
const f = (n: Int): Int => { while (n > 0) { return n; } return 0; };
export const main: Main = print(f(1));
