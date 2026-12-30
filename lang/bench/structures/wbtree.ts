// A weight-balanced tree (Adams; the shape of Haskell's Data.Map).
import { SetOps, drive } from "./lib/drive";
type T =
  | { tag: "leaf" }
  | { tag: "node"; size: Int; left: T; key: Int; right: T };
const leaf: T = { tag: "leaf" };
const size = (t: T): Int => match(t, { leaf: () => 0, node: (n) => n.size });
const node = (l: T, k: Int, r: T): T => ({ tag: "node", size: size(l) + size(r) + 1, left: l, key: k, right: r });
const delta = 3;
const ratio_ = 2;

const rotateLeft = (l: T, k: Int, r: T): T => match(r, {
  leaf: () => node(l, k, r),
  node: (n) => size(n.left) < ratio_ * size(n.right)
    ? node(node(l, k, n.left), n.key, n.right)
    : match(n.left, { leaf: () => node(l, k, r), node: (m) => node(node(l, k, m.left), m.key, node(m.right, n.key, n.right)) }),
});
const rotateRight = (l: T, k: Int, r: T): T => match(l, {
  leaf: () => node(l, k, r),
  node: (n) => size(n.right) < ratio_ * size(n.left)
    ? node(n.left, n.key, node(n.right, k, r))
    : match(n.right, { leaf: () => node(l, k, r), node: (m) => node(node(n.left, n.key, m.left), m.key, node(m.right, k, r)) }),
});
const balance = (l: T, k: Int, r: T): T => {
  const a = size(l);
  const b = size(r);
  return a + b <= 1 ? node(l, k, r)
    : delta * a < b ? rotateLeft(l, k, r)
    : delta * b < a ? rotateRight(l, k, r)
    : node(l, k, r);
};
const insert = (t: T, k: Int): T => match(t, {
  leaf: () => node(leaf, k, leaf),
  node: (n) => k < n.key ? balance(insert(n.left, k), n.key, n.right)
    : n.key < k ? balance(n.left, n.key, insert(n.right, k))
    : t,
});
const smallest = (t: T, otherwise: Int): Int => match(t, { leaf: () => otherwise, node: (n) => smallest(n.left, n.key) });
const withoutSmallest = (t: T): T => match(t, {
  leaf: () => leaf,
  node: (n) => match(n.left, { leaf: () => n.right, node: (_) => balance(withoutSmallest(n.left), n.key, n.right) }),
});
const glue = (l: T, r: T): T => match(l, {
  leaf: () => r,
  node: (_) => match(r, { leaf: () => l, node: (m) => balance(l, smallest(r, m.key), withoutSmallest(r)) }),
});
const remove = (t: T, k: Int): T => match(t, {
  leaf: () => leaf,
  node: (n) => k < n.key ? balance(remove(n.left, k), n.key, n.right)
    : n.key < k ? balance(n.left, n.key, remove(n.right, k))
    : glue(n.left, n.right),
});
const has = (t: T, k: Int): boolean => match(t, {
  leaf: () => false,
  node: (n) => k < n.key ? has(n.left, k) : n.key < k ? has(n.right, k) : true,
});
const keys = (t: T, out: List<Int>): List<Int> => match(t, {
  leaf: () => out,
  node: (n) => keys(n.right, keys(n.left, out).append(n.key)),
});
const sound = (t: T): boolean => match(t, {
  leaf: () => true,
  node: (n) => {
    const a = size(n.left);
    const b = size(n.right);
    return n.size === a + b + 1 && (a + b <= 1 || (a <= delta * b && b <= delta * a)) && sound(n.left) && sound(n.right);
  },
});
const ops: SetOps<T> = {
  empty: leaf,
  insert: (t, k) => insert(t, k),
  remove: (t, k) => remove(t, k),
  has: (t, k) => has(t, k),
  keys: (t) => keys(t, list<Int>()),
  sound: (t) => sound(t),
};
export const main: Main = drive<T>(ops);
