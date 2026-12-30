// expect: -1 is negative, and `Byte` has no negative numbers
const f = (b: Byte): Int => b.toInt();
export const main: Main = print(f(-1));
