// A red-black tree with deletion (Okasaki's insertion, Kahrs's deletion), persistent.
import { SetOps, drive } from "./lib/drive";
type T =
  | { tag: "leaf" }
  | { tag: "node"; red: boolean; left: T; key: Int; right: T };
type Node = { left: T; key: Int; right: T };
const leaf: T = { tag: "leaf" };
const R = (left: T, key: Int, right: T): T => ({ tag: "node", red: true, left: left, key: key, right: right });
const B = (left: T, key: Int, right: T): T => ({ tag: "node", red: false, left: left, key: key, right: right });
const coloured = (t: T, red: boolean): Option<Node> => match(t, {
  leaf: () => none<Node>(),
  node: (n) => n.red === red ? some<Node>({ left: n.left, key: n.key, right: n.right }) : none<Node>(),
});
const asRed = (t: T): Option<Node> => coloured(t, true);
const asBlack = (t: T): Option<Node> => coloured(t, false);
const twoReds = (a: T, x: Int, b: T, y: Int, c: T, z: Int, d: T): T => R(B(a, x, b), y, B(c, z, d));

const balance = (a: T, x: Int, b: T): T => match(asRed(a), {
  some: (l) => match(asRed(b), {
    some: (r) => twoReds(l.value.left, l.value.key, l.value.right, x, r.value.left, r.value.key, r.value.right),
    none: () => match(asRed(l.value.left), {
      some: (ll) => twoReds(ll.value.left, ll.value.key, ll.value.right, l.value.key, l.value.right, x, b),
      none: () => match(asRed(l.value.right), {
        some: (lr) => twoReds(l.value.left, l.value.key, lr.value.left, lr.value.key, lr.value.right, x, b),
        none: () => balanceRight(a, x, b),
      }),
    }),
  }),
  none: () => balanceRight(a, x, b),
});
const balanceRight = (a: T, x: Int, b: T): T => match(asRed(b), {
  some: (r) => match(asRed(r.value.right), {
    some: (rr) => twoReds(a, x, r.value.left, r.value.key, rr.value.left, rr.value.key, rr.value.right),
    none: () => match(asRed(r.value.left), {
      some: (rl) => twoReds(a, x, rl.value.left, rl.value.key, rl.value.right, r.value.key, r.value.right),
      none: () => B(a, x, b),
    }),
  }),
  none: () => B(a, x, b),
});

const blacken = (t: T): T => match(t, { leaf: () => leaf, node: (n) => B(n.left, n.key, n.right) });
const redden = (t: T): T => match(t, { leaf: () => leaf, node: (n) => R(n.left, n.key, n.right) });
const ins = (t: T, k: Int): T => match(t, {
  leaf: () => R(leaf, k, leaf),
  node: (n) => k < n.key ? (n.red ? R(ins(n.left, k), n.key, n.right) : balance(ins(n.left, k), n.key, n.right))
    : n.key < k ? (n.red ? R(n.left, n.key, ins(n.right, k)) : balance(n.left, n.key, ins(n.right, k)))
    : t,
});
const has = (t: T, k: Int): boolean => match(t, {
  leaf: () => false,
  node: (n) => k < n.key ? has(n.left, k) : n.key < k ? has(n.right, k) : true,
});

const balLeft = (a: T, x: Int, b: T): T => match(asRed(a), {
  some: (l) => R(B(l.value.left, l.value.key, l.value.right), x, b),
  none: () => match(asBlack(b), {
    some: (r) => balance(a, x, R(r.value.left, r.value.key, r.value.right)),
    none: () => match(asRed(b), {
      none: () => B(a, x, b),
      some: (r) => match(asBlack(r.value.left), {
        some: (rl) => R(B(a, x, rl.value.left), rl.value.key, balance(rl.value.right, r.value.key, redden(r.value.right))),
        none: () => B(a, x, b),
      }),
    }),
  }),
});
const balRight = (a: T, x: Int, b: T): T => match(asRed(b), {
  some: (r) => R(a, x, B(r.value.left, r.value.key, r.value.right)),
  none: () => match(asBlack(a), {
    some: (l) => balance(R(l.value.left, l.value.key, l.value.right), x, b),
    none: () => match(asRed(a), {
      none: () => B(a, x, b),
      some: (l) => match(asBlack(l.value.right), {
        some: (lr) => R(balance(redden(l.value.left), l.value.key, lr.value.left), lr.value.key, B(lr.value.right, x, b)),
        none: () => B(a, x, b),
      }),
    }),
  }),
});
const append_ = (a: T, b: T): T => match(a, {
  leaf: () => b,
  node: (l) => match(b, {
    leaf: () => a,
    node: (r) => l.red && r.red
      ? match(asRed(append_(l.right, r.left)), {
          some: (m) => R(R(l.left, l.key, m.value.left), m.value.key, R(m.value.right, r.key, r.right)),
          none: () => R(l.left, l.key, R(append_(l.right, r.left), r.key, r.right)),
        })
      : !l.red && !r.red
        ? match(asRed(append_(l.right, r.left)), {
            some: (m) => R(B(l.left, l.key, m.value.left), m.value.key, B(m.value.right, r.key, r.right)),
            none: () => balLeft(l.left, l.key, B(append_(l.right, r.left), r.key, r.right)),
          })
        : r.red ? R(append_(a, r.left), r.key, r.right) : R(l.left, l.key, append_(l.right, b)),
  }),
});
const del = (t: T, k: Int): T => match(t, {
  leaf: () => leaf,
  node: (n) => k < n.key
    ? match(asBlack(n.left), { some: (_) => balLeft(del(n.left, k), n.key, n.right), none: () => R(del(n.left, k), n.key, n.right) })
    : n.key < k
      ? match(asBlack(n.right), { some: (_) => balRight(n.left, n.key, del(n.right, k)), none: () => R(n.left, n.key, del(n.right, k)) })
      : append_(n.left, n.right),
});

const keys = (t: T, out: List<Int>): List<Int> => match(t, {
  leaf: () => out,
  node: (n) => keys(n.right, keys(n.left, out).append(n.key)),
});
// no red node has a red child, and every path has as many black nodes: -1 if not
const blackHeight = (t: T): Int => match(t, {
  leaf: () => 1,
  node: (n) => {
    const l = blackHeight(n.left);
    const r = blackHeight(n.right);
    const clash = n.red && (asRed(n.left).map((_) => true).orElse(false) || asRed(n.right).map((_) => true).orElse(false));
    return clash || l !== r || l < 0 ? -1 : n.red ? l : l + 1;
  },
});

const ops: SetOps<T> = {
  empty: leaf,
  insert: (t, k) => blacken(ins(t, k)),
  remove: (t, k) => has(t, k) ? blacken(del(t, k)) : t,
  has: (t, k) => has(t, k),
  keys: (t) => keys(t, list<Int>()),
  sound: (t) => blackHeight(t) > 0,
};
export const main: Main = drive<T>(ops);
