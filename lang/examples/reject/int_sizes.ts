// expect: integers of different sizes do not mix: `Int32` where `Int` is needed
const two: Int32 = 2;
const one: Int = 1;
export const main: Main = print((one + two).show());
