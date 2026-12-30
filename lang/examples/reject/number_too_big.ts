// expect: 300 does not fit in `Byte`
const low = (b: Byte): Int => b.toInt();
export const main: Main = print(low(300).show());
