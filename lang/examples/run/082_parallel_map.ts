const isPrime = (n: Int, d: Int): boolean => n < d * d ? true : d.nonZero().map((z) => n % z === 0).orElse(false) ? false : isPrime(n, d + 1);
const countFrom = (start: Int): IO<Int> => pure(range(start, start + 1000).filter((n) => n > 1 && isPrime(n, 2)).len());
export const main: Main = parallel(list(0, 1000, 2000, 3000), countFrom)
  .andThen((counts) => print(join(counts.map((c) => c.show()), " "), counts.sum().show()));
