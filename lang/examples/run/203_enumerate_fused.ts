// `enumerate` inside a pipeline counts the items that reach it, without building the pairs.
const after = (xs: List<Int>): string =>
  show(xs.filter((x) => x % 2 === 1).enumerate().map((e) => e.index * 100 + e.item));
const before = (xs: List<Int>): string =>
  show(xs.enumerate().filter((e) => e.index % 2 === 0).map((e) => e.item));
const twice = (xs: List<Int>): Int =>
  xs.enumerate().map((e) => e.index + e.item).enumerate().fold(0, (n: Int, e) => n + e.index * e.item);
const kept = (xs: List<Int>): string => show(xs.enumerate());
export const main: Main = `${after(list(1, 2, 3, 4, 5))} ${before(list(7, 8, 9))} ${twice(list(1, 2, 3))} ${kept(list(4))}`;
