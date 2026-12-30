// expect: 256 does not fit in `Byte`
const f = (b: Byte): Int => b.toInt();
export const main: Main = print(f(256));
