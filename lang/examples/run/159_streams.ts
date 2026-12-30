// Endless sequences, computed only as far as they are read. `take` is what makes one
// finite, and only a finite one can be folded or listed.
const divides = (d: Int, n: Int): boolean => match(d.nonZero(), { some: (x) => n % x.value === 0, none: () => false });
// `takeWhile` alone gives no promise of an end, so `take` bounds the search as well.
const isPrime = (n: Int): boolean => n < 2 ? false
  : countFrom(2).takeWhile((d) => d * d <= n).take(n).find((d) => divides(d, n)).map((_) => false).orElse(true);
type Pair = { a: Int; b: Int };
const show = (items: List<Int>): string => join(items.map((n) => n.show()), " ");
const primes = countFrom(2).filter(isPrime, 1000); // no 1000 composites in a row this low
const fibonacci = iterate<Pair>({ a: 0, b: 1 }, (p) => ({ a: p.b, b: p.a + p.b })).map((p) => p.a);
// Collatz: an `unfold` that stops by itself, which the types cannot know, so `take` bounds it.
const collatz = (start: Int): Stream<Int, "endless"> => unfold(start, (n) =>
  n === 1 ? none() : some({ item: n, next: n % 2 === 0 ? n / 2 : n * 3 + 1 }));

export const main: Main = Do(function* () {
  yield* print(show(primes.take(10).toList()));
  yield* print(show(fibonacci.drop(10).take(5).toList()));
  yield* print(show(collatz(27).take(1000).scan(0, (top, n) => top < n ? n : top).fold(list<Int>(), (_, top) => list(top))));
  yield* print(join(stream(list("a", "b", "c")).zip(countFrom(1)).map((p) => `${p.first}${p.second.show()}`).toList(), ","));
  return unit;
});
