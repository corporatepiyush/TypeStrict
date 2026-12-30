// A definition only one branch of `?:` reads is worked out in that branch: at every setting.
const at = (xs: List<Int>, i: Int): Int => {
  const item = xs.at(i);
  return i < xs.len() ? item : 0 - 1;
};
// but not past a later step that could update what it reads
const popped = (h: List<Int>): Int => {
  const last = h.at(h.len() - 1);
  const shorter = h.dropLast();
  return shorter.len() === 0 ? shorter.len() : last * 100 + shorter.len();
};
export const main: Main = print(at(list(1, 2, 3), 1).show(), at(list(1, 2, 3), 9).show(), popped(list(4, 5, 6)).show());
