// `sorted()` writes into a list nothing else holds, and copies one that is still read.
const draw = (n: Int): List<Int> => range(0, n).map((i) => (i * 7919) % 101).reverse();
const kept = range(0, 20).map((i) => (i * 7) % 20);
const twice = (xs: List<Int>): List<Int> => xs.sorted();
export const main: Main = print(
  join(draw(9).sorted().map((n) => n.show()), " "),
  join(kept.sorted().map((n) => n.show()), " "),
  join(twice(kept).map((n) => n.show()), " "),
  join(kept.map((n) => n.show()), " "),
);
