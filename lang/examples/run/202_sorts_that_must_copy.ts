// Sorting and reversing may be done in place only when nobody will look at the list again.
const again = (xs: List<Int>): string => {
  const up = xs.sorted();
  const back = xs.reverse();
  return `${show(xs)} ${show(up)} ${show(back)}`;
};
const once = (n: Int): List<Int> => range(0, n).map((i) => (i * 7) % 11).sorted();
const twice = (n: Int): string => {
  const made = range(0, n).map((i) => (i * 5) % 9);
  return `${show(made.sorted())} ${show(made)}`;
};
export const main: Main = `${again(list(3, 1, 2))} | ${show(once(8))} | ${twice(6)}`;
