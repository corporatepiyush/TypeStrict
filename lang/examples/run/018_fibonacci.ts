const fib = (n: Int): Int => n < 2 ? n : fib(n - 1) + fib(n - 2);
export const main: Main = print(fib(30).show());
