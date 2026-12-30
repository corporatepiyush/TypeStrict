// A splay tree (JetStream's splay): every access moves what it found to the root. Here the
// tree is immutable, so it is a test of allocation and collection.
type Tree =
  | { tag: "nil" }
  | { tag: "node"; key: Int; left: Tree; right: Tree };
const nil: Tree = { tag: "nil" };
const node = (key: Int, left: Tree, right: Tree): Tree => ({ tag: "node", key: key, left: left, right: right });

type Split = { smaller: Tree; larger: Tree };
const split = (t: Tree, pivot: Int): Split => match(t, {
  nil: () => ({ smaller: nil, larger: nil }),
  node: (n) => n.key <= pivot
    ? match(n.right, {
        nil: () => ({ smaller: t, larger: nil }),
        node: (r) => r.key <= pivot
          ? splitRight(node(n.key, n.left, r.left), r.key, split(r.right, pivot))
          : splitMiddle(n.key, n.left, r.key, r.right, split(r.left, pivot)),
      })
    : match(n.left, {
        nil: () => ({ smaller: nil, larger: t }),
        node: (l) => l.key <= pivot
          ? splitMiddle(l.key, l.left, n.key, n.right, split(l.right, pivot))
          : splitLeft(split(l.left, pivot), l.key, node(n.key, l.right, n.right)),
      }),
});
const splitRight = (lower: Tree, key: Int, s: Split): Split => ({ smaller: node(key, lower, s.smaller), larger: s.larger });
const splitLeft = (s: Split, key: Int, upper: Tree): Split => ({ smaller: s.smaller, larger: node(key, s.larger, upper) });
const splitMiddle = (lowKey: Int, low: Tree, highKey: Int, high: Tree, s: Split): Split =>
  ({ smaller: node(lowKey, low, s.smaller), larger: node(highKey, s.larger, high) });

const insert = (t: Tree, key: Int): Tree => {
  const s = split(t, key);
  return node(key, s.smaller, s.larger);
};
const withoutLargest = (t: Tree): Tree => match(t, {
  nil: () => nil,
  node: (n) => match(n.right, { nil: () => n.left, node: (_) => node(n.key, n.left, withoutLargest(n.right)) }),
});
const largest = (t: Tree, otherwise: Int): Int => match(t, { nil: () => otherwise, node: (n) => largest(n.right, n.key) });
const remove = (t: Tree, key: Int): Tree => {
  const s = split(t, key);
  const top = largest(s.smaller, -1);
  return match(s.smaller, {
    nil: () => s.larger,
    node: (_) => top === key ? join_(withoutLargest(s.smaller), s.larger) : join_(s.smaller, s.larger),
  });
};
const join_ = (a: Tree, b: Tree): Tree => match(a, { nil: () => b, node: (_) => node(largest(a, 0), withoutLargest(a), b) });

const next = (seed: Int): Int => (seed * 1103515245 + 12345) % 2147483648;
type World = { tree: Tree; seed: Int };
const grow = (w: World, i: Int, n: Int): World =>
  i < n ? grow({ tree: insert(w.tree, next(w.seed) % 1000003), seed: next(w.seed) }, i + 1, n) : w;
// each round adds keys and takes the largest away
const churn = (w: World, i: Int, n: Int): World =>
  i < n
    ? churn({ tree: remove(insert(w.tree, next(w.seed) % 1000003), largest(w.tree, 0)), seed: next(w.seed) }, i + 1, n)
    : w;
const sum = (t: Tree): Int => match(t, { nil: () => 0, node: (n) => sum(n.left) + n.key + sum(n.right) });

const run = (): string => {
  const w = churn(grow({ tree: nil, seed: 42 }, 0, 8000), 0, 200000);
  return sum(w.tree).show();
};
export const main: Main = run();
