// expect: integers of different sizes do not mix: `Int` where `Byte` is needed
const g = (b: Byte): Byte => b;
const f = (a: Int): Byte => g(a);
export const main: Main = print(f(1));
