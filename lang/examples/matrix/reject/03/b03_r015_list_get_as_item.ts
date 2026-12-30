// expect: `+` works on two integers, two `number`s or two `string`s, not on `Option<Int>` and `number`
export const main: Main = print(list(1).get(0) + 1);
