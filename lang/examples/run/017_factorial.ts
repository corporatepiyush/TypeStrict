const factorial = (n: Int): Int => n <= 1 ? 1 : n * factorial(n - 1);
export const main: Main = print(join(range(0, 11).map((n) => factorial(n).show()), " "));
