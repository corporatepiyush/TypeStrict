const sum = (n: Int): Int => n === 0 ? 0 : n + sum(n - 1);
const even = (n: Int): boolean => n === 0 ? true : odd(n - 1);
const odd = (n: Int): boolean => n === 0 ? false : even(n - 1);
const ack = (m: Int, n: Int): Int => m === 0 ? n + 1 : n === 0 ? ack(m - 1, 1) : ack(m - 1, ack(m, n - 1));
const fib = (n: Int): Int => n < 2 ? n : fib(n - 1) + fib(n - 2);
export const main: Main = Do(function* () {
  yield* print(sum(100000));
  yield* print(even(1000001));
  yield* print(odd(1000001));
  yield* print(ack(2, 300));
  yield* print(ack(3, 5));
  return yield* print(fib(27));
});
