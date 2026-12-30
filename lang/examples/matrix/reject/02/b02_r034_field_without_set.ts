// expect: `field(...)` is followed at once by `.set(value)` or `.update(change)`
type R = { a: Int; b: string };
const base: R = { a: 1, b: "x" };
const f = (r: R): Int => { const p = field(r, (x) => x.a); return p.set(1).a; };
export const main: Main = print(f(base));
