// expect: a parameter has no default value
const f = (x: Int = 5): Int => x;
export const main: Main = print(f(1).show());
