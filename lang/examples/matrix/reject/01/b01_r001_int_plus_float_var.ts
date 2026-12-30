// expect: `+` works on two integers, two `number`s or two `string`s, not on `Int` and `number`
const f = (a: Int): number => a + 2.5;
export const main: Main = print(f(1));
