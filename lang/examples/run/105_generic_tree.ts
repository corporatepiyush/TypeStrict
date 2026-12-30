type Tree<T> = { tag: "leaf" } | { tag: "node"; left: Tree<T>; item: T; right: Tree<T> };
const insert = <T>(t: Tree<T>, x: T, o: Ord<T>): Tree<T> => match(t, {
  leaf: () => ({ tag: "node", left: t, item: x, right: t }),
  node: (n) => match(o.compare(x, n.item), {
    less: () => ({ tag: "node", left: insert(n.left, x, o), item: n.item, right: n.right }),
    equal: () => t,
    greater: () => ({ tag: "node", left: n.left, item: n.item, right: insert(n.right, x, o) }),
  }),
});
const walk = <T>(t: Tree<T>): List<T> => match(t, { leaf: () => list<T>(), node: (n) => walk(n.left).append(n.item).concat(walk(n.right)) });
const empty: Tree<Int> = { tag: "leaf" };
const t = list(5, 2, 8, 1).fold<Tree<Int>>(empty, (acc, x) => insert(acc, x, intOrd));
export const main: Main = print(join(walk(t).map((x) => x.show()), " "));
