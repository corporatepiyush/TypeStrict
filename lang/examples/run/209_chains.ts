// Chains of list operations are one loop each, and give what building every list would give.
const xs = range(0, 20);
const none_ = xs.filter((x) => x > 100);
const even = (x: Int): boolean => x % 2 === 0;
const twice = (x: Int): List<Int> => list(x, x * 10);
const show = (l: List<Int>): string => join(l.map((x) => x.show()), ",");
const maybe = (o: Option<Int>): string => o.map((x) => x.show()).orElse("-");

const searches = (limit: Int): string =>
  `${maybe(xs.map((x) => x * x).find((x) => x > limit))} ${maybe(xs.find(even))} ${maybe(none_.map((x) => x).find(even))} ${xs.map((x) => x + 1).any((x) => x === limit)} ${xs.any(even)} ${none_.any(even)} ${xs.map((x) => x * 2).all(even)} ${xs.all(even)} ${none_.all(even)} ${xs.count(even)}`;
const extremes = (): string =>
  `${maybe(xs.map((x) => (x * 7) % 13).maximum())} ${maybe(xs.map((x) => (x * 7) % 13).minimum())} ${maybe(none_.map((x) => x).maximum())} ${maybe(xs.maximum())}`;
const ends = (n: Int): string =>
  join(list(show(xs.map((x) => x + 1).take(n)), show(xs.map((x) => x + 1).drop(17)), show(xs.take(3).map((x) => x * 2)), show(xs.map((x) => x).take(0 - 1)), show(xs.drop(2).take(3).filter(even).map((x) => x)), show(xs.map((x) => x).drop(50)), show(xs.takeWhile((x) => x < 4)), show(xs.map((x) => x * 3).takeWhile((x) => x < 10)), show(xs.filter(even).take(2).map((x) => x + 1))), "|");
const flat = (): string =>
  join(list(show(xs.take(3).flatMap((x) => list(x, x + 100))), show(range(0, 3).flatMap(twice)), show(range(0, 4).flatMap((x) => range(0, x)).filter(even)), show(range(0, 3).flatMap((x) => list<Int>())), maybe(xs.flatMap(twice).find((x) => x > 25)), show(range(0, 3).flatMap(twice).flatMap(twice).take(5))), "|");
const pairs = (): string => {
  const words = range(0, 5);
  const zipped = xs.zip(words).map((p) => p.first * 100 + p.second);
  const numbered = xs.filter(even).enumerate().map((p) => p.index * 1000 + p.item).take(4);
  const split = xs.map((x) => x * 3).partition(even);
  return `${show(zipped)} ${show(numbered)} ${show(split.matching)} / ${show(split.rest)} ${xs.zip(none_).len()} ${words.zip(xs).map((p) => p.second).sum()}`;
};
export const main: Main = print(searches(50), extremes(), ends(4), flat(), pairs());
