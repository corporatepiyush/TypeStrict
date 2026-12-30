// expect: `in` does not exist: a value's fields are fixed by its type
const f = (x: { a: Int }): boolean => "a" in x;
export const main: Main = print(f({ a: 1 }));
