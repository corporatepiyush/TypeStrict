// expect: this may be zero: a `NonZero` is needed, not `Between<0, 5>`
const f = (a: Int, b: Between<0, 5>): Int => a / b;
export const main: Main = print(f(10, 0));
