// Generic functions passed on where the type parameter sits inside what they take, returned by
// other functions, or bounded and used with operators.
const rev = <T>(l: List<T>): List<T> => l.reverse();
const get_ = <T>(r: { v: T }): T => r.v;
const k = (a: string): (<B>(b: B) => string) => <B>(b: B): string => a;
const below = <T extends Int>(a: T, b: T): boolean => a < b;
const total = <T extends Int>(a: T, b: T): Int => a + b;

export const main: Main = print(
  show(list(list(1, 2, 3)).map(rev)),
  list({ v: 1 }, { v: 2 }).map(get_).sum(),
  list(1, 2).map(k("z")).len(),
  below(1, 2),
  total(2, 3),
);
