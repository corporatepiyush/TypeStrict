// expect: expected `Int`, but this is `string`
const f = (t: [Int, string]): Int => t[0];
export const main: Main = print(f(["a", 1]));
