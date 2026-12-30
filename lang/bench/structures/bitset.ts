// A bit set in 64-bit words: a sieve of primes, then set algebra and counting.
type B = List<Integer<"u64">>;
const limit = 4000000;
const words: Natural = 62500;
const one: Integer<"u64"> = 1;
const bit = (i: Int): Integer<"u64"> => one.shiftLeft(i.and(63));
const has = (s: B, i: Int): boolean => s.at(i.shiftRight(6)).and(bit(i)) !== 0;
const add = (s: B, i: Int): B => s.update(i.shiftRight(6), (w) => w.or(bit(i)));
const mark = (s: B, at: Int, step: Int): B => at < limit ? mark(add(s, at), at + step, step) : s;
const sieve = (composite: B, p: Int): B => {
  const prime = p * p < limit && !has(composite, p);
  return limit <= p * p ? composite : sieve(prime ? mark(composite, p * p, p) : composite, p + 1);
};
const every = (s: B, at: Int, step: Int): B => at < limit ? every(add(s, at), at + step, step) : s;
const count = (s: B): Int => s.fold(0, (t, w) => t + w.onesCount());
const combine = (a: B, b: B, f: (x: Integer<"u64">, y: Integer<"u64">) => Integer<"u64">): B => generate(words, (i) => f(a.at(i), b.at(i)));
const run = (): string => {
  const composite = sieve(add(add(filled(words, 0), 0), 1), 2);
  const primes = limit - count(composite);
  const sevens = every(filled(words, 0), 0, 7);
  const thirds = every(filled(words, 0), 0, 3);
  const shared = count(combine(sevens, thirds, (x, y) => x.and(y)));
  const either = count(combine(sevens, thirds, (x, y) => x.or(y)));
  const only = count(combine(sevens, thirds, (x, y) => x.and(y.not())));
  const primeSevens = count(combine(sevens, composite, (x, y) => x.and(y.not())));
  return `${primes.show()} ${shared.show()} ${either.show()} ${only.show()} ${primeSevens.show()}`;
};
export const main: Main = run();
