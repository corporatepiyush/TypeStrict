// expect: the length must be one known number
const f = (n: Int): number => gridOf(n, 2, (r, c) => 1.0).sum();
export const main: Main = print(f(2));
