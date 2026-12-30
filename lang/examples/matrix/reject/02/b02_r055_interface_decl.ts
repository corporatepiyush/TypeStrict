// expect: `interface` only declares a kind
interface R { a: Int }
const f = (r: R): Int => r.a;
export const main: Main = print(f({ a: 1 }));
