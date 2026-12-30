const sum = (n: Int, total: Int): Int => n === 0 ? total : sum(n - 1, total + n);
export const main: Main = print(sum(10000000, 0).show());
