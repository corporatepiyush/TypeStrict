// A directed graph as adjacency lists: breadth-first search, components, topological order.
import { next, pick } from "./lib/drive";
type G = List<List<Int>>;
const nodes: Natural = 20000;
const addEdge = (g: G, a: Int, b: Int): G => g.update(a, (es) => es.append(b));
type Built = { forward: G; both: G; seed: Int };
// edges go from a smaller to a larger number, so there are no cycles
const build = (m: Built, i: Int): Built => {
  const s1 = next(m.seed);
  const s2 = next(s1);
  const a = pick(s1, 19999);
  const b = (a + 1 + pick(s2, 500)).min(19999);
  return i < 40000 ? build({ forward: addEdge(m.forward, a, b), both: addEdge(addEdge(m.both, a, b), b, a), seed: s2 }, i + 1) : m;
};
type Visit = { seen: List<Int>; queue: List<Int> };
const relax = (v: Visit, to: Int, distance: Int): Visit =>
  v.seen.at(to) < 0 ? { seen: v.seen.set(to, distance), queue: v.queue.append(to) } : v;
const bfs = (g: G, v: Visit, head: Int): Visit => {
  const more = head < v.queue.len();
  const node = more ? v.queue.at(head) : 0;
  const distance = more ? v.seen.at(node) + 1 : 0;
  return more ? bfs(g, g.at(node).fold(v, (acc: Visit, to) => relax(acc, to, distance)), head + 1) : v;
};
const from = (g: G, start: Int, v: Visit): Visit => {
  const head = v.queue.len();
  return v.seen.at(start) < 0 ? bfs(g, { seen: v.seen.set(start, 0), queue: v.queue.append(start) }, head) : v;
};
type Parts = { visit: Visit; count: Int };
const components = (g: G, i: Int, p: Parts): Parts => {
  const new_ = i < 20000 && p.visit.seen.at(i) < 0;
  return i < 20000 ? components(g, i + 1, { visit: from(g, i, p.visit), count: new_ ? p.count + 1 : p.count }) : p;
};
type Topo = { waiting: List<Int>; ready: List<Int> };
const release = (t: Topo, to: Int): Topo => {
  const left = t.waiting.at(to) - 1;
  return { waiting: t.waiting.set(to, left), ready: left === 0 ? t.ready.append(to) : t.ready };
};
const topo = (g: G, t: Topo, head: Int): Topo => head < t.ready.len()
  ? topo(g, g.at(t.ready.at(head)).fold(t, (acc: Topo, to) => release(acc, to)), head + 1)
  : t;
const roots = (waiting: List<Int>, i: Int, ready: List<Int>): Topo =>
  i < waiting.len() ? roots(waiting, i + 1, waiting.at(i) === 0 ? ready.append(i) : ready) : { waiting: waiting, ready: ready };
const incoming = (g: G, i: Int, counts: List<Int>): List<Int> =>
  i < 20000 ? incoming(g, i + 1, g.at(i).fold(counts, (c: List<Int>, to) => c.update(to, (n) => n + 1))) : counts;
const run = (): string => {
  const made = build({ forward: filled(nodes, list<Int>()), both: filled(nodes, list<Int>()), seed: 19 }, 0);
  const reach = from(made.forward, 0, { seen: filled(nodes, -1), queue: list<Int>() });
  const distances = reach.queue.fold(0, (t, n) => t + reach.seen.at(n));
  const parts = components(made.both, 0, { visit: { seen: filled(nodes, -1), queue: list<Int>() }, count: 0 });
  const order = topo(made.forward, roots(incoming(made.forward, 0, filled(nodes, 0)), 0, list<Int>()), 0).ready;
  return `${reach.queue.len().show()} ${distances.show()} ${parts.count.show()} ${order.len().show()}`;
};
export const main: Main = run();
