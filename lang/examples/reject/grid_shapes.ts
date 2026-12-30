// expect: the grid shapes differ
const a = gridOf(2, 3, (_, x) => 1);
export const main: Main = print(a.mul(a).sum());
