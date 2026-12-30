// expect: these two can never be equal: `Int` and `string`
const f = (a: Int, b: string): boolean => a === b;
export const main: Main = print(f(1, "1"));
