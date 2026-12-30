// A range that is only walked is never built, with a literal function or a named one.
const even = (n: Int): boolean => n % 2 === 0;
const double = (n: Int): Int => n * 2;
const add = (a: Int, b: Int): Int => a + b;
const few = list(5, 6, 7);
export const main: Main = print(
  range(0, 1000).count(even).show(),
  range(0, 1000).count((n) => n % 3 === 0).show(),
  join(range(0, 5).map(double).map((n) => n.show()), ","),
  range(0, 100).fold(0, add).show(),
  range(0, 100).sum().show(),
  range(3, 3).map(double).len().show(),
  join(few.map((n) => n + 1).filter(even).map((n) => n.show()), " "),
  few.filter((n) => n > 100).len().show(),
  few.fold(100, add).show(),
);
