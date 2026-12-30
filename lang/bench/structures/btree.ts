// A B-tree of minimum degree 8, with deletion by borrowing and merging (CLRS), persistent.
import { SetOps, drive } from "./lib/drive";
type Node = { keys: List<Int>; kids: List<Node> };
const degree = 8;
const fullSize = 15;
const empty: Node = { keys: list<Int>(), kids: list<Node>() };
const isLeaf = (n: Node): boolean => n.kids.len() === 0;
const keyAt = (n: Node, i: Int): Int => n.keys.get(i).orElse(0);
const kid = (n: Node, i: Int): Node => n.kids.get(i).orElse(empty);
const insertAt = <T>(xs: List<T>, i: Int, x: T): List<T> => xs.insertAt(i, x);
const removeAt = <T>(xs: List<T>, i: Int): List<T> => xs.removeAt(i);
const replaceAt = <T>(xs: List<T>, i: Int, x: T): List<T> => xs.set(i, x);
// the first position whose key is not below k
const position = (n: Node, k: Int, i: Int): Int => i < n.keys.len() && keyAt(n, i) < k ? position(n, k, i + 1) : i;
const at = (n: Node, k: Int): Int => position(n, k, 0);
const present = (n: Node, i: Int, k: Int): boolean => i < n.keys.len() && keyAt(n, i) === k;

const has = (n: Node, k: Int): boolean => {
  const i = at(n, k);
  return present(n, i, k) || (!isLeaf(n) && has(kid(n, i), k));
};

// split the full child i into two around its middle key, which moves up
const split = (n: Node, i: Int): Node => {
  const child = kid(n, i);
  const left: Node = { keys: child.keys.take(degree - 1), kids: child.kids.take(degree) };
  const right: Node = { keys: child.keys.drop(degree), kids: child.kids.drop(degree) };
  return { keys: insertAt<Int>(n.keys, i, keyAt(child, degree - 1)), kids: insertAt<Node>(replaceAt<Node>(n.kids, i, left), i + 1, right) };
};
const insertInto = (n: Node, k: Int): Node => {
  const i = at(n, k);
  return isLeaf(n) ? { keys: insertAt<Int>(n.keys, i, k), kids: n.kids } : descend(n, k, i);
};
const descend = (n: Node, k: Int, i: Int): Node => {
  const ready = kid(n, i).keys.len() === fullSize ? split(n, i) : n;
  const j = at(ready, k);
  return present(ready, j, k) ? ready : { keys: ready.keys, kids: replaceAt<Node>(ready.kids, j, insertInto(kid(ready, j), k)) };
};
const insert = (root: Node, k: Int): Node => has(root, k) ? root
  : root.keys.len() === fullSize ? insertInto(split({ keys: list<Int>(), kids: list(root) }, 0), k)
  : insertInto(root, k);

// child i, the key after it and child i + 1 become one node
const merge = (n: Node, i: Int): Node => {
  const l = kid(n, i);
  const r = kid(n, i + 1);
  const joined: Node = { keys: l.keys.append(keyAt(n, i)).concat(r.keys), kids: l.kids.concat(r.kids) };
  return { keys: removeAt<Int>(n.keys, i), kids: replaceAt<Node>(removeAt<Node>(n.kids, i + 1), i, joined) };
};
const fromLeft = (n: Node, i: Int): Node => {
  const child = kid(n, i);
  const left = kid(n, i - 1);
  const separator = keyAt(n, i - 1);
  const grown: Node = { keys: list(separator).concat(child.keys), kids: left.kids.drop(left.keys.len()).concat(child.kids) };
  const shrunk: Node = { keys: left.keys.take(left.keys.len() - 1), kids: left.kids.take(left.keys.len()) };
  return { keys: replaceAt<Int>(n.keys, i - 1, keyAt(left, left.keys.len() - 1)), kids: replaceAt<Node>(replaceAt<Node>(n.kids, i - 1, shrunk), i, grown) };
};
const fromRight = (n: Node, i: Int): Node => {
  const child = kid(n, i);
  const right = kid(n, i + 1);
  const grown: Node = { keys: child.keys.append(keyAt(n, i)), kids: child.kids.concat(right.kids.take(1)) };
  const shrunk: Node = { keys: right.keys.drop(1), kids: right.kids.drop(1) };
  return { keys: replaceAt<Int>(n.keys, i, keyAt(right, 0)), kids: replaceAt<Node>(replaceAt<Node>(n.kids, i, grown), i + 1, shrunk) };
};
const largest = (n: Node): Int => isLeaf(n) ? keyAt(n, n.keys.len() - 1) : largest(kid(n, n.keys.len()));
const smallest = (n: Node): Int => isLeaf(n) ? keyAt(n, 0) : smallest(kid(n, 0));

// every node entered here has at least `degree` keys, or is the root
const removeFrom = (n: Node, k: Int): Node => {
  const i = at(n, k);
  return isLeaf(n)
    ? (present(n, i, k) ? { keys: removeAt<Int>(n.keys, i), kids: n.kids } : n)
    : present(n, i, k) ? removeInner(n, k, i) : removeBelow(n, k, i);
};
const removeInner = (n: Node, k: Int, i: Int): Node => {
  const left = kid(n, i);
  const right = kid(n, i + 1);
  return degree <= left.keys.len() ? replaceKey(n, i, largest(left), i)
    : degree <= right.keys.len() ? replaceKey(n, i, smallest(right), i + 1)
    : into(merge(n, i), k, i);
};
// put a neighbour in the key's place, then remove that neighbour from the child it came from
const replaceKey = (n: Node, i: Int, neighbour: Int, child: Int): Node => ({
  keys: replaceAt<Int>(n.keys, i, neighbour),
  kids: replaceAt<Node>(n.kids, child, removeFrom(kid(n, child), neighbour)),
});
const into = (n: Node, k: Int, i: Int): Node => ({ keys: n.keys, kids: replaceAt<Node>(n.kids, i, removeFrom(kid(n, i), k)) });
const removeBelow = (n: Node, k: Int, i: Int): Node => {
  return degree <= kid(n, i).keys.len() ? into(n, k, i)
    : i > 0 && degree <= kid(n, i - 1).keys.len() ? into(fromLeft(n, i), k, i)
    : i < n.keys.len() && degree <= kid(n, i + 1).keys.len() ? into(fromRight(n, i), k, i)
    : i < n.keys.len() ? into(merge(n, i), k, i)
    : into(merge(n, i - 1), k, i - 1);
};
const remove = (root: Node, k: Int): Node => {
  const out = removeFrom(root, k);
  return out.keys.len() === 0 && !isLeaf(out) ? kid(out, 0) : out;
};

const keys = (n: Node, out: List<Int>): List<Int> => isLeaf(n) ? out.concat(n.keys) : walk(n, 0, out);
const walk = (n: Node, i: Int, out: List<Int>): List<Int> => {
  const below = keys(kid(n, i), out);
  return i < n.keys.len() ? walk(n, i + 1, below.append(keyAt(n, i))) : below;
};
// node sizes within bounds, keys in order, and every leaf at the same depth
const depth = (n: Node, root: boolean): Int => {
  const sized = n.keys.len() <= fullSize && (root || degree - 1 <= n.keys.len());
  const below = n.kids.map((c) => depth(c, false));
  const level = below.get(0).orElse(0);
  return !sized || !(isLeaf(n) || n.kids.len() === n.keys.len() + 1) || !below.all((d) => d === level) || level < 0 ? -1 : level + 1;
};

const ops: SetOps<Node> = {
  empty: empty,
  insert: (t, k) => insert(t, k),
  remove: (t, k) => remove(t, k),
  has: (t, k) => has(t, k),
  keys: (t) => keys(t, list<Int>()),
  sound: (t) => depth(t, true) > 0,
};
export const main: Main = drive<Node>(ops);
