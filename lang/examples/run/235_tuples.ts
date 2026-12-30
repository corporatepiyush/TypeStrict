// Tuples are values: built with brackets where a tuple is expected, read by position.
type Pair = [Int, string];
const make = (n: Int): Pair => [n, n.show()];
const first = (p: Pair): Int => p[0];
const nest: [Pair, boolean] = [[1, "a"], true];
const swap = <A, B>(p: [A, B]): [B, A] => [p[1], p[0]];
const pairs = list<Pair>([2, "b"], [1, "a"]);
export const main: Main = print(
  first(make(7)), make(7)[1], nest[0][1], swap<Int, string>([3, "c"])[0],
  make(1) === make(1), make(1) === make(2), show(nest), show(pairs.sorted()), pairs.map((p) => p[0]).sum(),
);
