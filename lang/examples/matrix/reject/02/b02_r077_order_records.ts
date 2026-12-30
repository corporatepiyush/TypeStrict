// expect: this operator needs two of the same kind (number or string), not `R` and `R`
type R = { a: Int };
const f = (a: R, b: R): boolean => a < b;
export const main: Main = print(f({ a: 1 }, { a: 2 }));
