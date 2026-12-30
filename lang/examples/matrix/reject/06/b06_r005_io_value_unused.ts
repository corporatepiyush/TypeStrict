// expect: `p` is declared and never used
const f = (n: Int): Int => { const p = print(n); return n; };
export const main: Main = print(f(1));
