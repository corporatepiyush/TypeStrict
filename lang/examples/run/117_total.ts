type Tree = { tag: "leaf" } | { tag: "node"; left: Tree; right: Tree; kids: List<Tree> };
const size = (t: Tree): Total<Int> => match(t, {
  leaf: () => 1,
  node: (n) => size(n.left) + size(n.right) + n.kids.fold(0, (a, k) => a + size(k)),
});
const fact = (n: Int): Total<Int> => n <= 0 ? 1 : n * fact(n - 1);
const leaf: Tree = { tag: "leaf" };
export const main: Main = print(size({ tag: "node", left: leaf, right: leaf, kids: list(leaf) }).show(), fact(5).show());
