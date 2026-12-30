// expect: error:
type R = { a: Int };
const f = (r: R): Int => match(r, { a: () => 1 });
export const main: Main = print(f({ a: 1 }));
