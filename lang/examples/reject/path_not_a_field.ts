// expect: names a field
type R = { a: Int };
const f = (r: R): R => field(r, (x) => x.a + 1).set(2);
export const main: Main = print(show(f({ a: 1 })));
