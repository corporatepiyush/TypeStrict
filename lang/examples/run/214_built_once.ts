// What never changes is built once, and an update through it still leaves it as it was.
const start = (i: Int): List<Int> => {
  const fixed = list(1, 2, 3);
  return fixed.set(0, fixed.at(0) + i).append(i);
};
const names = (): List<string> => list("a", "b");
const show = (xs: List<Int>): string => join(xs.map((x) => x.show()), ",");
export const main: Main = print(show(start(1)), show(start(2)), show(start(1)), join(names().set(0, "z"), ""), join(names(), ""));
