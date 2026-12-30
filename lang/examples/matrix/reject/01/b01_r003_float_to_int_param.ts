// expect: expected `Int`, but this is `number`
const g = (a: Int): Int => a;
export const main: Main = print(g(2.5));
