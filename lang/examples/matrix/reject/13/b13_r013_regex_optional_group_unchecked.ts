// expect: `+` works on two integers, two `number`s or two `string`s, not on `Option<Int>` and `number`
const r = regex("x(?<a>\\d+)?");
export const main: Main = print(r.parse("x").map((v) => v.a + 1).orElse(0));
