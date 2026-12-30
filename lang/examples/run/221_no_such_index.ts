// An index a list does not have changes nothing; `insertAt` goes to the nearer end.
const show = (xs: List<Int>): string => join(xs.map((n) => n.show()), "");
const bump = (n: Int): Int => n + 1;
const base = list(1, 2, 3);
const many = (xs: List<Int>, i: Int): List<Int> => i >= 6 ? xs : many(xs.set(i, i).update(i + 1, bump).swap(i, 0 - 1).removeAt(9), i + 1);
export const main: Main = print(
  show(base.set(9, 0)),
  show(base.set(-1, 0)),
  show(base.update(3, bump)),
  show(base.swap(0, 7)),
  show(base.removeAt(-1)),
  show(base.insertAt(10, 4)),
  show(base.insertAt(-5, 0)),
  show(many(list(0, 0, 0, 0), 0)),
  show(base),
);
