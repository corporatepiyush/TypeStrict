// expect: `y` is declared and never used
const f = (x: Int): Int => { const y = x + 1; return x; };
export const main: Main = print(f(1));
