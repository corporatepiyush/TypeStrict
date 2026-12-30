// expect: use `const name = (...) => ...`
function f(x: Int): Int { return x; }
export const main: Main = print(f(1));
