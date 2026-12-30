// expect: integers of different sizes do not mix: `Int` where `Byte` is needed
const tag = (n: Int): Bytes => byteOf(n);
export const main: Main = print(tag(5).hex());
