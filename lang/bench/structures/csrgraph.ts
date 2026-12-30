// A compressed sparse row graph: two flat arrays. Breadth-first search and PageRank.
import { next, pick } from "./lib/drive";
const n = 50000;
const m = 300000;
type Edges = { from: List<Int>; to: List<Int>; seed: Int };
const draw = (e: Edges, i: Int): Edges => {
  const a = next(e.seed);
  const b = next(a);
  return i < m ? draw({ from: e.from.set(i, pick(a, 50000)), to: e.to.set(i, pick(b, 50000)), seed: b }, i + 1) : e;
};
type Csr = { start: List<Int>; target: List<Int> };
const place = (from: List<Int>, to: List<Int>, next_: List<Int>, target: List<Int>, i: Int): List<Int> => {
  const more = i < m;
  const source = more ? from.at(i) : 0;
  const slot = more ? next_.at(source) : 0;
  return more ? place(from, to, next_.set(source, slot + 1), target.set(slot, to.at(i)), i + 1) : target;
};
const build = (e: Edges): Csr => {
  const degree = range(0, m).fold(filled(50000, 0), (d: List<Int>, i) => d.update(e.from.at(i), (x) => x + 1));
  const start = list(0).concat(degree).runningSum();
  const next_ = start.take(n);
  const target = place(e.from, e.to, next_, filled(300000, 0), 0);
  return { start: start, target: target };
};
type Visit = { seen: List<Int>; queue: List<Int> };
const edges = (g: Csr, v: Visit, i: Int, end: Int, distance: Int): Visit => {
  const to = i < end ? g.target.get(i).orElse(0) : 0;
  const new_ = i < end && v.seen.at(to) < 0;
  return i < end ? edges(g, new_ ? { seen: v.seen.set(to, distance), queue: v.queue.append(to) } : v, i + 1, end, distance) : v;
};
const bfs = (g: Csr, v: Visit, head: Int): Visit => {
  const more = head < v.queue.len();
  const node = more ? v.queue.at(head) : 0;
  return more ? bfs(g, edges(g, v, g.start.get(node).orElse(0), g.start.get(node + 1).orElse(0), v.seen.at(node) + 1), head + 1) : v;
};
const spread = (g: Csr, out: List<number>, i: Int, end: Int, share: number): List<number> =>
  i < end ? spread(g, out.update(g.target.get(i).orElse(0), (x) => x + share), i + 1, end, share) : out;
const sweep = (g: Csr, rank: List<number>, out: List<number>, node: Int): List<number> => {
  const more = node < n;
  const a = more ? g.start.get(node).orElse(0) : 0;
  const b = more ? g.start.get(node + 1).orElse(0) : 0;
  const share = more && a < b ? 0.85 * rank.at(node) / (b - a).toFloat() : 0.0;
  return more ? sweep(g, rank, spread(g, out, a, b, share), node + 1) : out;
};
const rank = (g: Csr, r: List<number>, rounds: Int): List<number> => rounds <= 0 ? r : rank(g, sweep(g, r, filled(50000, 0.15 / 50000), 0), rounds - 1);
const run = (): string => {
  const g = build(draw({ from: filled(300000, 0), to: filled(300000, 0), seed: 23 }, 0));
  const v = bfs(g, { seen: filled(50000, -1).set(0, 0), queue: list<Int>().append(0) }, 0);
  const distances = v.queue.fold(0, (t, x) => t + v.seen.at(x));
  const r = rank(g, filled(50000, 1.0 / 50000), 20);
  const top = r.fold(0.0, (best, x) => best.max(x));
  return `${v.queue.len().show()} ${distances.show()} ${top.toFixed(9)} ${r.sum().toFixed(6)}`;
};
export const main: Main = run();
