// A trie over lower-case letters, in one flat array of 26 children a node.
import { word } from "./lib/words";
const width = 26;
type T = { kids: List<Int>; ends: List<Int>; nodes: Int };
const codeAt = (w: Bytes, i: Int): Int => w.at(i).orElse(97) - 97;
const insert = (t: T, w: Bytes, i: Int, node: Int): T => {
  const slot = node * width + codeAt(w, i);
  const child = t.kids.at(slot);
  return w.length() <= i ? { kids: t.kids, ends: t.ends.update(node, (n) => n + 1), nodes: t.nodes }
    : child > 0 ? insert(t, w, i + 1, child)
    : insert({ kids: t.kids.set(slot, t.nodes), ends: t.ends, nodes: t.nodes + 1 }, w, i + 1, t.nodes);
};
// the node a prefix leads to, or none
const walk = (t: T, w: Bytes, i: Int, node: Int): Int => {
  const done = w.length() <= i;
  const child = done ? 0 : t.kids.at(node * width + codeAt(w, i));
  return done ? node : child === 0 ? -1 : walk(t, w, i + 1, child);
};
const below = (t: T, node: Int, letter: Int): Int => {
  const done = width <= letter;
  const child = done ? 0 : t.kids.at(node * width + letter);
  return done ? t.ends.at(node) : (child === 0 ? 0 : below(t, child, 0)) + below(t, node, letter + 1);
};
const count = (t: T, prefix: string): Int => {
  const node = walk(t, utf8(prefix), 0, 0);
  return node < 0 ? 0 : below(t, node, 0);
};
const fill = (t: T, i: Int): T => i < 40000 ? fill(insert(t, utf8(word(i)), 0, 0), i + 1) : t;
const found = (t: T, w: string): boolean => {
  const node = walk(t, utf8(w), 0, 0);
  return node >= 0 && t.ends.at(node) > 0;
};
const run = (): string => {
  const t = fill({ kids: filled(5200000, 0), ends: filled(200000, 0), nodes: 1 }, 0);
  const hits = range(0, 80000).map((i) => found(t, word(i)) ? 1 : 0);
  const prefixes = list("ka", "karo", "shi", "preter", "zzz", "o", "s", "anan");
  return `${hits.sum().show()} ${join(prefixes.map((p) => count(t, p).show()), " ")}`;
};
export const main: Main = run();
