// Disjoint sets with path halving and union by size, then Kruskal's spanning tree.
import { next, pick } from "./lib/drive";
type U = { parent: List<Int>; size: List<Int>; sets: Int };
type Found = { parent: List<Int>; root: Int };
const find = (parent: List<Int>, x: Int): Found => {
  const p = parent.at(x);
  const g = parent.at(p);
  return p === x ? { parent: parent, root: x } : find(parent.set(x, g), g);
};
type Joined = { u: U; merged: boolean };
const union = (u: U, a: Int, b: Int): Joined => {
  const x = find(u.parent, a);
  const y = find(x.parent, b);
  const sx = u.size.at(x.root);
  const sy = u.size.at(y.root);
  const same_ = x.root === y.root;
  const big = sx < sy ? y.root : x.root;
  const small = sx < sy ? x.root : y.root;
  return same_
    ? { u: { parent: y.parent, size: u.size, sets: u.sets }, merged: false }
    : { u: { parent: y.parent.set(small, big), size: u.size.set(big, sx + sy), sets: u.sets - 1 }, merged: true };
};
const n: Natural = 100000;
const fresh_ = (): U => ({ parent: generate(n, (i) => i), size: filled(n, 1), sets: 100000 });
type Run = { u: U; weight: Int; used: Int };
const kruskal = (edges: List<Int>, i: Int, run: Run): Run => match(edges.get(i), {
  none: () => run,
  some: (e) => {
    // weight, then the two ends, packed in one integer
    const w = e.value / 10000000000;
    const a = e.value / 100000 % 100000;
    const b = e.value % 100000;
    const j = union(run.u, a, b);
    return kruskal(edges, i + 1, { u: j.u, weight: j.merged ? run.weight + w : run.weight, used: j.merged ? run.used + 1 : run.used });
  },
});
const draw = (i: Int, seed: Int, out: List<Int>): List<Int> => {
  const a = next(seed);
  const b = next(a);
  const c = next(b);
  const edge = pick(a, 10000) * 10000000000 + pick(b, 100000) * 100000 + pick(c, 100000);
  return i < 150000 ? draw(i + 1, c, out.append(edge)) : out;
};
const run = (): string => {
  const done = kruskal(draw(0, 29, list<Int>()).sorted(), 0, { u: fresh_(), weight: 0, used: 0 });
  return `${done.weight.show()} ${done.used.show()} ${done.u.sets.show()}`;
};
export const main: Main = run();
