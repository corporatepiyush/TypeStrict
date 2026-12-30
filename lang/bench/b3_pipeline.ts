const once = (seed: Int): Int => range(0, 1000).map((n) => n + seed).filter((n) => n % 3 === 0).map((n) => n * n).sum();
const loop = (i: Int, total: Int): Int => i === 0 ? total : loop(i - 1, total + once(i));
export const main: Main = print(loop(3000, 0).show());
