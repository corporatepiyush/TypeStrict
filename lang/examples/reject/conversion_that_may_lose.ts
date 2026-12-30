// expect: this may not be a `Byte`
const low = (n: Int): Byte => n.toByte();
export const main: Main = print(low(300).show());
