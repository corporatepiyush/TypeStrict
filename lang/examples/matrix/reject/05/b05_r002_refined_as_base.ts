// expect: `+` works on two integers, two `number`s or two `string`s, not on `Refined<Int, "Even">` and `number`
const even = newtype<Int, "Even">("Even", (n) => n % 2 === 0);
const f = (e: Refined<Int, "Even">): Int => e + 1;
export const main: Main = print(even.parse(2).map(f).orElse(0));
