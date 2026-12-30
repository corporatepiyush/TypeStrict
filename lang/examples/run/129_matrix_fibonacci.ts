// Fibonacci by squaring a 2x2 grid; the shapes are checked while compiling.
const step = gridOf(2, 2, (i, j) => i === 1 && j === 1 ? 0 : 1);
const identity = gridOf(2, 2, (i, j) => i === j ? 1 : 0);
const power = (m: Grid<2, 2>, n: Int): Grid<2, 2> =>
  n <= 0 ? identity : n % 2 === 0 ? power(m.mul(m), n / 2) : m.mul(power(m, n - 1));
const fib = (n: Int): string => text(power(step, n).at(0, 1).orElse(0));
export const main: Main = print(join(list(1, 10, 50, 70).map(fib), " "));
