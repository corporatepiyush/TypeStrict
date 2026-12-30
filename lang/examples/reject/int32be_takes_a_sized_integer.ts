// expect: integers of different sizes do not mix
const f = (n: Int): Bytes => int32be(n);
export const main: Main = print(f(1).hex());
