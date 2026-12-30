// expect: integers of different sizes do not mix
const one: Int = 1;
const small: Byte = 2;
export const main: Main = print((one + small).show());
