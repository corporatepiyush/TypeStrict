// A t-digest: quantiles of a stream from a few hundred weighted centres, fine at the ends.
import { next, pick } from "./lib/drive";
type Centre = { mean: number; weight: number };
type T = { centres: List<Centre>; buffer: List<number>; count: number };
const compression = 200.0;
const scale_ = (q: number): number => compression / (2 * 3.141592653589793) * (2 * q - 1).asin();
const byMean = (xs: List<Centre>): List<Centre> => {
  // sort positions by value: values are whole and below 2^31, so one integer holds both
  const keys = xs.enumerate().map((e) => (e.item.mean * 1000).floor().toInt().orElse(0) * 10000 + e.index).sorted();
  return keys.map((k) => xs.get(k % 10000).orElse({ mean: 0, weight: 0 }));
};
type Merge = { done: List<Centre>; held: Centre; before: number };
const merge = (m: Merge, c: Centre, total: number): Merge => {
  const q0 = m.before / total;
  const q2 = (m.before + m.held.weight + c.weight) / total;
  const fits = scale_(q2.min(1)) - scale_(q0) <= 1;
  const weight = m.held.weight + c.weight;
  return fits
    ? { done: m.done, held: { mean: m.held.mean + (c.mean - m.held.mean) * c.weight / weight, weight: weight }, before: m.before }
    : { done: m.done.append(m.held), held: c, before: m.before + m.held.weight };
};
const compress = (t: T): T => {
  const all = byMean(t.centres.concat(t.buffer.map((x): Centre => ({ mean: x, weight: 1 }))));
  const start: Merge = { done: list<Centre>(), held: all.get(0).orElse({ mean: 0, weight: 0 }), before: 0 };
  const m = all.drop(1).fold(start, (acc: Merge, c) => merge(acc, c, t.count));
  return { centres: m.done.append(m.held), buffer: list<number>(), count: t.count };
};
const add = (t: T, x: number): T => {
  const grown: T = { centres: t.centres, buffer: t.buffer.append(x), count: t.count + 1 };
  return grown.buffer.len() < 500 ? grown : compress(grown);
};
type Seek = { before: number; value: number; found: boolean };
const quantile = (t: T, q: number): number => {
  const target = q * t.count;
  return t.centres.fold({ before: 0.0, value: 0.0, found: false }, (s: Seek, c) =>
    s.found ? s : { before: s.before + c.weight, value: c.mean, found: target <= s.before + c.weight }).value;
};
type Run = { digest: T; exact: List<Int>; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const a = pick(seed, 1000);
  const x = a * a + pick(next(seed), 1000);
  return i < 200000 ? step({ digest: add(run.digest, x.toFloat()), exact: run.exact.append(x), seed: next(seed) }, i + 1) : run;
};
// the rank of the answer is within 1% of the rank asked for
const rankOk = (sorted: List<Int>, value: number, q: number): boolean => {
  const n = sorted.len();
  const low = (n.toFloat() * (q - 0.01)).max(0).toInt().orElse(0);
  const high = (n.toFloat() * (q + 0.01)).min(n.toFloat() - 1).toInt().orElse(0);
  return sorted.at(low).toFloat() <= value && value <= sorted.at(high).toFloat();
};
const run = (): string => {
  const done = step({ digest: { centres: list<Centre>(), buffer: list<number>(), count: 0 }, exact: list<Int>(), seed: 53 }, 0);
  const t = compress(done.digest);
  const sorted = done.exact.sorted();
  const qs = list(0.01, 0.1, 0.25, 0.5, 0.75, 0.9, 0.99);
  const good = qs.map((q) => rankOk(sorted, quantile(t, q), q) ? "y" : "n");
  return `n=${sorted.len().show()} centres_few=${text(t.centres.len() < 500)} ${join(good, "")} median=${sorted.at(100000).show()}`;
};
export const main: Main = run();
