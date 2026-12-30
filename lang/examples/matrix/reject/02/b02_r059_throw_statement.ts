// expect: `throw` does not exist
const f = (x: Int): Int => { throw x; };
export const main: Main = print(f(1));
