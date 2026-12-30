// expect: this may be zero: a `NonZero` is needed, not `Int`
const g = (n: NonZero): Int => 1 / n;
const f = (n: Int): Int => g(n);
export const main: Main = print(f(3));
