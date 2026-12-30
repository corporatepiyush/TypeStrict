// expect: this may be zero: a `NonZero` is needed, not `Int`
const f = (a: Int, b: Int): Int => a / b;
export const main: Main = print(f(1, 2));
