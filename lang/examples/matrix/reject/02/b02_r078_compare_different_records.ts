// expect: the field `b` is missing: `{ b: Int
const f = (x: { a: Int }, y: { b: Int }): boolean => x === y;
export const main: Main = print(f({ a: 1 }, { b: 2 }));
