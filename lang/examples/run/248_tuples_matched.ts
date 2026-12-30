// A tuple matched position by position, taken apart with a part skipped, and shown the same way
// by a derived `Show` and by `show`; constants beside a union of numbers and a marked number.
type Point = [Int, Int];
type Die = 1 | 2 | 3;
const where = (p: Point): string =>
  match(p).case([0, 0], (_) => "origin").case([0, anything], (_) => "on y").case([anything, 0], (_) => "on x").else((_) => "off");
const second = (p: Point): Int => { const [, b] = p; return b; };
const low = (d: Die): boolean => 1 === d || d < 2;
const near = (x: Finite): boolean => x === x && x < 2.0;
const shown = derive<[string, Int]>();

export const main: Main = print(
  where([0, 0]), where([0, 5]), where([5, 0]), where([1, 1]),
  second([1, 2]),
  low(1), low(3),
  finite(1.5).map(near).orElse(false),
  shown.show(["a", 1]), show<[string, Int]>(["a", 1]),
);
