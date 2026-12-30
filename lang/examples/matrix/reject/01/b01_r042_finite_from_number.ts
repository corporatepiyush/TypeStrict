// expect: expected `Finite`, but this is `number`
const f = (x: number): Finite => x;
export const main: Main = print(f(1.0));
