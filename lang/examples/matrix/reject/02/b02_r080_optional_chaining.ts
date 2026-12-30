// expect: `?.` does not exist: there is nothing to be undefined
const f = (o: { a: Int }): Int => o?.a;
export const main: Main = print(f({ a: 1 }));
