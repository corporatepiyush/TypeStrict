// Shortest paths on a random graph, with the queue kept in the built-in ordered Dict.
type Edge = { to: Int; weight: Int };
const next = (seed: Int): Int => (seed * 1103515245 + 12345) % 2147483648;
type Made = { edges: List<List<Edge>>; seed: Int };
const link = (m: Made, i: Int): Made => {
  const from = i % 20000;
  const a = next(m.seed);
  const b = next(a);
  return i < 120000
    ? link({ edges: m.edges.update(from, (es) => es.append({ to: a.shiftRight(8) % 20000, weight: b.shiftRight(8) % 1000 + 1 })), seed: b }, i + 1)
    : m;
};
type Search = { queue: Dict<Int, Int>; best: List<Int> };
const relax = (s: Search, base: Int, e: Edge): Search => {
  const reach = base + e.weight;
  const old = s.best.at(e.to);
  return reach < old
    ? { queue: s.queue.remove(old * 32768 + e.to).set(reach * 32768 + e.to, e.to), best: s.best.set(e.to, reach) }
    : s;
};
const run = (s: Search, edges: List<List<Edge>>): Search =>
  match(s.queue.firstKey(), {
    none: () => s,
    some: (first) => {
      const node = first.value % 32768;
      const base = s.best.at(node);
      return run(edges.at(node).fold({ queue: s.queue.remove(first.value), best: s.best }, (acc: Search, e) => relax(acc, base, e)), edges);
    },
  });
const far = 1000000000;
const solve = (): string => {
  const graph = link({ edges: filled(20000, list<Edge>()), seed: 7 }, 0);
  const done = run({ queue: dict<Int, Int>().set(0, 0), best: filled(20000, far).set(0, 0) }, graph.edges);
  return `${done.best.fold(0, (t, d) => d < far ? t + d : t).show()} ${done.best.at(19999).show()}`;
};
export const main: Main = solve();
