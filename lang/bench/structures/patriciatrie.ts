// A radix tree: one node per branching point, with the letters between them on the edge.
import { word } from "./lib/words";
type Node = { count: Int; total: Int; edges: List<Edge> };
type Edge = { label: string; child: Node };
const empty: Node = { count: 0, total: 0, edges: list<Edge>() };
const leaf = (count: Int): Node => ({ count: count, total: count, edges: list<Edge>() });
const common = (a: string, b: string, n: Int): Int =>
  n < a.length() && n < b.length() && a.slice(n, n + 1) === b.slice(n, n + 1) ? common(a, b, n + 1) : n;
const startIndex = (edges: List<Edge>, w: string, i: Int): Int => match(edges.get(i), {
  none: () => -1,
  some: (e) => e.value.label.slice(0, 1) === w.slice(0, 1) ? i : startIndex(edges, w, i + 1),
});
const replace = (xs: List<Edge>, i: Int, x: Edge): List<Edge> => xs.set(i, x);
const edgeAt = (n: Node, i: Int): Edge => n.edges.get(i).orElse({ label: "", child: empty });
const insert = (n: Node, w: string): Node => {
  const i = startIndex(n.edges, w, 0);
  return w === "" ? { count: n.count + 1, total: n.total + 1, edges: n.edges }
    : i < 0 ? { count: n.count, total: n.total + 1, edges: n.edges.append({ label: w, child: leaf(1) }) }
    : into(n, w, i, edgeAt(n, i));
};
const into = (n: Node, w: string, i: Int, e: Edge): Node => {
  const shared = common(w, e.label, 0);
  const rest = w.slice(shared, w.length());
  // the word leaves the edge part way: split it there
  const split_: Node = { count: 0, total: e.child.total, edges: list({ label: e.label.slice(shared, e.label.length()), child: e.child }) };
  const child = shared === e.label.length() ? insert(e.child, rest) : insert(split_, rest);
  return { count: n.count, total: n.total + 1, edges: replace(n.edges, i, { label: w.slice(0, shared), child: child }) };
};
const find = (n: Node, w: string): Int => {
  const i = startIndex(n.edges, w, 0);
  const e = i < 0 ? { label: "", child: empty } : edgeAt(n, i);
  return w === "" ? n.count : i < 0 || !w.startsWith(e.label) ? 0 : find(e.child, w.slice(e.label.length(), w.length()));
};
const under = (n: Node, prefix: string): Int => {
  const i = startIndex(n.edges, prefix, 0);
  const e = i < 0 ? { label: "", child: empty } : edgeAt(n, i);
  return prefix === "" ? n.total
    : i < 0 ? 0
    : e.label.startsWith(prefix) ? e.child.total
    : prefix.startsWith(e.label) ? under(e.child, prefix.slice(e.label.length(), prefix.length()))
    : 0;
};
const fill = (n: Node, i: Int): Node => i < 40000 ? fill(insert(n, word(i)), i + 1) : n;
const run = (): string => {
  const t = fill(empty, 0);
  const hits = range(0, 80000).count((i) => find(t, word(i)) > 0);
  const prefixes = list("ka", "karo", "shi", "preter", "zzz", "o", "s", "anan");
  return `${hits.show()} ${join(prefixes.map((p) => under(t, p).show()), " ")}`;
};
export const main: Main = run();
