// expect: this may not be a `Byte`: handle the Option, or, if it is a conversion and the low bits are what is wanted, ask with `...Wrapping()`
const f = (n: Int): Byte => n.toByte();
export const main: Main = print(f(1));
