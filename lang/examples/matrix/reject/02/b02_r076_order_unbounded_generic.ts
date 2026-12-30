// expect: this operator needs two of the same kind (number or string), not `T` and `T`
const f = <T>(a: T, b: T): boolean => a < b;
export const main: Main = print(f(1, 2));
