// expect: a template takes
type P = { a: Int };
const p: P = { a: 1 };
export const main: Main = print(`p=${p}`);
