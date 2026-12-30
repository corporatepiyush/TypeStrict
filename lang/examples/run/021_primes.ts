const divides = (d: Int, n: Int): boolean => d.nonZero().map((z) => n % z === 0).orElse(false);
const isPrime = (n: Int, d: Int): boolean => n < 2 ? false : n < d * d ? true : divides(d, n) ? false : isPrime(n, d + 1);
export const main: Main = print(join(range(1, 100).filter((n) => isPrime(n, 2)).map((n) => n.show()), " "));
