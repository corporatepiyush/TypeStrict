// expect: this may be zero: a `NonZero` is needed, not `Int`; check with `.nonZero()`, or write
export const f = (a: Int, b: Int): Int => a / b;
