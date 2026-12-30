// expect: is missing: `B` needs it
type A = { x: Int };
type B = { y: Int };
const a: A = { x: 1 };
const b: B = { y: 1 };
export const main: Main = print(text(a === b));
