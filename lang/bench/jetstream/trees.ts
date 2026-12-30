// Binary trees: many short-lived trees built and counted while one long-lived tree stays.
type Tree = { tag: "leaf" } | { tag: "node"; left: Tree; right: Tree };
const make = (depth: Int): Tree =>
  depth <= 0 ? { tag: "leaf" } : { tag: "node", left: make(depth - 1), right: make(depth - 1) };
const count = (t: Tree): Int => match(t, { leaf: () => 1, node: (n) => 1 + count(n.left) + count(n.right) });
const deepest = 18;
const two = (n: Int): Int => n <= 0 ? 1 : 2 * two(n - 1);
const kept = make(deepest);
const row = (depth: Int): string => {
  const trees = two(deepest - depth + 4);
  const total = range(0, trees).fold(0, (sum: Int, _) => sum + count(make(depth)));
  return `${trees}@${depth}:${total}`;
};
const rows = range(0, 8).map((i) => row(4 + 2 * i));
export const main: Main = print(join(rows, " "), "kept", count(kept));
