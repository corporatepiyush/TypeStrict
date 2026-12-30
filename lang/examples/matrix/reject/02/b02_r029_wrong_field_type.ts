// expect: expected `Int`, but this is `string`
type R = { a: Int; b: string };
const base: R = { a: 1, b: "x" };
const f = (r: R): Int => r.a;
export const main: Main = print(f({ a: "1", b: "s" }), base.a);
