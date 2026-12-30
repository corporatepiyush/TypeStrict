// An interval tree: a balanced tree by start, each node knowing the greatest end below it.
import { next, pick, mix } from "./lib/drive";
type T =
  | { tag: "leaf" }
  | { tag: "node"; height: Int; start: Int; end: Int; reach: Int; left: T; right: T };
const leaf: T = { tag: "leaf" };
const height = (t: T): Int => match(t, { leaf: () => 0, node: (n) => n.height });
const reach = (t: T): Int => match(t, { leaf: () => -1, node: (n) => n.reach });
const node = (l: T, start: Int, end: Int, r: T): T =>
  ({ tag: "node", height: height(l).max(height(r)) + 1, start: start, end: end, reach: end.max(reach(l)).max(reach(r)), left: l, right: r });
const rotateRight = (l: T, start: Int, end: Int, r: T): T => match(l, {
  leaf: () => node(l, start, end, r),
  node: (n) => height(n.right) <= height(n.left)
    ? node(n.left, n.start, n.end, node(n.right, start, end, r))
    : match(n.right, { leaf: () => node(l, start, end, r), node: (m) => node(node(n.left, n.start, n.end, m.left), m.start, m.end, node(m.right, start, end, r)) }),
});
const rotateLeft = (l: T, start: Int, end: Int, r: T): T => match(r, {
  leaf: () => node(l, start, end, r),
  node: (n) => height(n.left) <= height(n.right)
    ? node(node(l, start, end, n.left), n.start, n.end, n.right)
    : match(n.left, { leaf: () => node(l, start, end, r), node: (m) => node(node(l, start, end, m.left), m.start, m.end, node(m.right, n.start, n.end, n.right)) }),
});
const balance = (l: T, start: Int, end: Int, r: T): T => {
  const a = height(l);
  const b = height(r);
  return b + 1 < a ? rotateRight(l, start, end, r)
    : a + 1 < b ? rotateLeft(l, start, end, r)
    : node(l, start, end, r);
};
const insert = (t: T, start: Int, end: Int): T => match(t, {
  leaf: () => node(leaf, start, end, leaf),
  node: (n) => start < n.start ? balance(insert(n.left, start, end), n.start, n.end, n.right) : balance(n.left, n.start, n.end, insert(n.right, start, end)),
});
// how many intervals share a point with [from, to], and the sum of their starts
type Found = { count: Int; starts: Int };
const search = (t: T, from: Int, to: Int, f: Found): Found => match(t, {
  leaf: () => f,
  node: (n) => n.reach < from ? f : visit(n.start, n.end, n.right, from, to, search(n.left, from, to, f)),
});
const visit = (start: Int, end: Int, right: T, from: Int, to: Int, f: Found): Found => {
  const mine: Found = start <= to && from <= end ? { count: f.count + 1, starts: f.starts + start } : f;
  return to < start ? mine : search(right, from, to, mine);
};
type Run = { tree: T; seed: Int };
const step = (run: Run, i: Int): Run => {
  const a = next(run.seed);
  const b = next(a);
  const from = pick(a, 1000000);
  return i < 30000 ? step({ tree: insert(run.tree, from, from + pick(b, 200)), seed: b }, i + 1) : run;
};
const probe = (t: T, i: Int, hash: Int): Int => {
  const from = i * 7919 % 1000000;
  const found = search(t, from, from + 100, { count: 0, starts: 0 });
  return i < 5000 ? probe(t, i + 1, mix(mix(hash, found.count), found.starts % 1000003)) : hash;
};
const run = (): string => {
  const t = step({ tree: leaf, seed: 41 }, 0).tree;
  return `${text(height(t) < 22)} ${reach(t).show()} ${probe(t, 0, 0).show()}`;
};
export const main: Main = run();
