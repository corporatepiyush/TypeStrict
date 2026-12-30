// expect: these cannot be compared: a value that may hold a function has no equality
type R = { g: (x: Int) => Int };
const r: R = { g: (x) => x };
export const main: Main = print(r === r);
