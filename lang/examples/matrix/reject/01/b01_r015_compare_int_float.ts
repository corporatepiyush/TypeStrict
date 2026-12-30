// expect: these two can never be equal: `Int` and `number`
const f = (a: Int, b: number): boolean => a === b;
export const main: Main = print(f(1, 1.0));
