// expect: `+` works on two integers, two `number`s or two `string`s, not on `Option<Int>` and `number`
const f = (o: Option<Int>): Int => o + 1;
export const main: Main = print(f(some(1)));
