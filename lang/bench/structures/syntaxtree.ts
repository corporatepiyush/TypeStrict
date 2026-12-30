// Arithmetic text parsed into a tree, then evaluated, measured and printed back.
import { next, pick, mix } from "./lib/drive";
type Tree =
  | { tag: "num"; v: Int }
  | { tag: "neg"; x: Tree }
  | { tag: "bin"; op: Int; l: Tree; r: Tree };
const num = (v: Int): Tree => ({ tag: "num", v: v });
const plus = 43;
const minus = 45;
const times = 42;
const open = 40;
type Read = { tree: Tree; at: Int };
const code = (s: Bytes, i: Int): Int => s.at(i).orElse(0);
const digits = (s: Bytes, i: Int, v: Int): Read => {
  const c = code(s, i);
  return c >= 48 && c <= 57 ? digits(s, i + 1, v * 10 + (c - 48)) : { tree: num(v), at: i };
};
const atom = (s: Bytes, i: Int): Read => {
  const c = code(s, i);
  return c === open ? closing(sum_(s, i + 1))
    : c === minus ? negate(atom(s, i + 1))
    : digits(s, i, 0);
};
const closing = (r: Read): Read => ({ tree: r.tree, at: r.at + 1 });
const negate = (r: Read): Read => ({ tree: { tag: "neg", x: r.tree }, at: r.at });
const join_ = (op: Int, l: Tree, r: Read): Read => ({ tree: { tag: "bin", op: op, l: l, r: r.tree }, at: r.at });
const products = (s: Bytes, r: Read): Read => code(s, r.at) === times ? products(s, join_(times, r.tree, atom(s, r.at + 1))) : r;
const product = (s: Bytes, i: Int): Read => products(s, atom(s, i));
const sums = (s: Bytes, r: Read): Read => {
  const c = code(s, r.at);
  return c === plus || c === minus ? sums(s, join_(c, r.tree, product(s, r.at + 1))) : r;
};
const sum_ = (s: Bytes, i: Int): Read => sums(s, product(s, i));
const modulus: NonZero = 1000003;
const value = (t: Tree): Int => match(t, {
  num: (n) => n.v,
  neg: (n) => (0) - value(n.x),
  bin: (b) => combine(b.op, value(b.l), value(b.r)),
});
const combine = (op: Int, a: Int, b: Int): Int => (op === plus ? a + b : op === minus ? a - b : a * b) % modulus;
const depth = (t: Tree): Int => match(t, {
  num: (_) => 1,
  neg: (n) => depth(n.x) + 1,
  bin: (b) => depth(b.l).max(depth(b.r)) + 1,
});
const name = (op: Int): string => op === plus ? "+" : op === minus ? "-" : "*";
const write = (t: Tree): string => match(t, {
  num: (n) => n.v.show(),
  neg: (n) => `-${write(n.x)}`,
  bin: (b) => `(${write(b.l)}${name(b.op)}${write(b.r)})`,
});
type Made = { text: string; seed: Int };
const expression = (seed: Int, depth_: Int): Made => {
  const a = next(seed);
  const what = a.shiftRight(8) % 5;
  return depth_ >= 6 || what === 0 ? { text: pick(a, 997).show(), seed: a }
    : what === 1 ? wrap(expression(a, depth_ + 1))
    : pair(what, expression(a, depth_ + 1), depth_);
};
const wrap = (m: Made): Made => ({ text: `-(${m.text})`, seed: m.seed });
const pair = (what: Int, left: Made, depth_: Int): Made => {
  const right = expression(left.seed, depth_ + 1);
  const op = what === 2 ? "+" : what === 3 ? "-" : "*";
  return { text: what === 4 ? `${left.text}${op}${right.text}` : `(${left.text}${op}${right.text})`, seed: right.seed };
};
const many = (i: Int, seed: Int, hash: Int): Int => {
  const made = expression(seed, 0);
  const tree = sum_(utf8(made.text), 0).tree;
  const again = sum_(utf8(write(tree)), 0).tree;
  return i < 5000 ? many(i + 1, made.seed, mix(mix(mix(hash, value(tree) + 1000003), value(again) + 1000003), (depth(tree) > 0 ? 1 : 0))) : hash;
};
export const main: Main = many(0, 17, 0).show();
