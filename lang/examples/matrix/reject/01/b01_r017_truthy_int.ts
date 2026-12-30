// expect: a condition must be `boolean`, not `Int`
const f = (a: Int): string => a ? "y" : "n";
export const main: Main = print(f(1));
