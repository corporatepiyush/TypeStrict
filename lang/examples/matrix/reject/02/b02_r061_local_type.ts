// expect: a type is declared at the top level, not inside a block
const f = (x: Int): Int => { type T = Int; const y: T = x; return y; };
export const main: Main = print(f(1));
