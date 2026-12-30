// expect: expected `Int`, but this is `string`
type R = { a: Int; b: string };
const base: R = { a: 1, b: "x" };
const f = (r: R): R => field(r, (x) => x.a).set("q");
export const main: Main = print(f(base).a);
