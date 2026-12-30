// expect: integers of different sizes do not mix: `Int` where `Byte` is needed
const f = (n: Int): Int => byteOf(n).length();
export const main: Main = print(f(1));
