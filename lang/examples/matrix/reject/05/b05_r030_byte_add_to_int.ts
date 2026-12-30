// expect: integers of different sizes do not mix: `Byte` where `Int` is needed
const f = (b: Byte): Int => b + 1000;
export const main: Main = print(f(1));
