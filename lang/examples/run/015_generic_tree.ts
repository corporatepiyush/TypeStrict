type Tree<T> = { tag: "tip" } | { tag: "fork"; left: Tree<T>; item: T; right: Tree<T> };
const size = <T>(t: Tree<T>): Int => match(t, { tip: () => 0, fork: (f) => size(f.left) + 1 + size(f.right) });
const tip: Tree<string> = { tag: "tip" };
const one: Tree<string> = { tag: "fork", left: tip, item: "a", right: tip };
const three: Tree<string> = { tag: "fork", left: one, item: "b", right: one };
export const main: Main = print(size(three).show(), size(one).show(), size(tip).show());
