type Tree = { tag: "leaf" } | { tag: "node"; left: Tree; value: Int; right: Tree };
const insert = (t: Tree, v: Int): Tree => match(t, {
  leaf: () => ({ tag: "node", left: { tag: "leaf" }, value: v, right: { tag: "leaf" } }),
  node: (n) => v < n.value
    ? { tag: "node", left: insert(n.left, v), value: n.value, right: n.right }
    : { tag: "node", left: n.left, value: n.value, right: insert(n.right, v) },
});
const walk = (t: Tree): List<Int> => match(t, {
  leaf: () => list<Int>(),
  node: (n) => walk(n.left).append(n.value).concat(walk(n.right)),
});
const height = (t: Tree): Int => match(t, {
  leaf: () => 0,
  node: (n) => height(n.left) < height(n.right) ? height(n.right) + 1 : height(n.left) + 1,
});
const tree = list(5, 3, 8, 1, 4, 9, 2).fold<Tree>({ tag: "leaf" }, insert);
export const main: Main = print(join(walk(tree).map((v) => v.show()), ","), height(tree).show());
