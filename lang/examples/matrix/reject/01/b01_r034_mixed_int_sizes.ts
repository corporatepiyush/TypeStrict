// expect: integers of different sizes do not mix: `Int32` where `Byte` is needed
const f = (a: Byte, b: Int32): Byte => a + b;
export const main: Main = print(f(1, 2));
