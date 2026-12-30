// expect: expected `number`, but this is `Int`
const g = (a: Int): number => a;
export const main: Main = print(g(3));
