// expect: the second argument of `field` names a field: `(x) => x.a.b`
type R = { a: Int; b: string };
const base: R = { a: 1, b: "x" };
const f = (r: R): R => field(r, (x) => x.a + 1).set(2);
export const main: Main = print(f(base).a);
