// expect: expected `Int`, but this is `string`
type R = { a: Int; b: string };
const base: R = { a: 1, b: "x" };
const f = (r: R): R => ({ ...r, a: "q" });
export const main: Main = print(f(base).a);
