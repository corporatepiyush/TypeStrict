// expect: `+` works on two integers, two `number`s or two `string`s, not on `IO<Int, never, "clock">` and `number`
const f = (): Int => now() + 1;
export const main: Main = print(f());
