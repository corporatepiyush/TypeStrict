const divides = (p: Int, n: Int): boolean => match(p.nonZero(), { some: (d) => n % d.value === 0, none: () => false });
const sieve = (candidates: List<Int>, found: List<Int>, limit: Int): List<Int> => match(view(candidates), {
  nil: () => found,
  cons: (c) => c.head * c.head > limit
    ? found.concat(candidates)
    : sieve(c.tail.filter((n) => !divides(c.head, n)), found.append(c.head), limit),
});
const all = Do(function* () {
  const primes = sieve(range(2, 10000), list<Int>(), 10000);
  yield* print(primes.len(), primes.sum(), show(primes.take(8)), show(primes.last()));
  return yield* print(show(primes.zipWith(primes.drop(1), (a, b) => b - a).maximum()), primes.filter((p) => p % 4 === 1).len());
});
export const main: Main = all;
