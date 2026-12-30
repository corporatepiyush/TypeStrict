// expect: expected `Int`, but this is `string`
const f = (b: boolean): Int => b ? 1 : "two";
export const main: Main = print(f(true));
