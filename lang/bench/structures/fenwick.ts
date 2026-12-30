// A Fenwick tree: prefix sums with point updates, both in O(log n).
import { next, pick, mix } from "./lib/drive";
type F = List<Int>;
const n = 100000;
const add = (t: F, i: Int, d: Int): F => i <= n ? add(t.update(i, (x) => x + d), i + i.and((0) - i), d) : t;
const prefix = (t: F, i: Int, total: Int): Int => i > 0 ? prefix(t, i.and(i - 1), total + t.at(i)) : total;
type Run = { t: F; seed: Int; seen: Int };
const step = (run: Run, i: Int): Run => i < 400000 ? step(one(run), i + 1) : run;
const one = (run: Run): Run => {
  const a = next(run.seed);
  const b = next(a);
  const at = pick(a, 100000) + 1;
  const to = pick(b, 100000) + 1;
  const seen = run.seen;
  return a.shiftRight(3) % 2 === 0
    ? { t: add(run.t, at, pick(b, 1000)), seed: b, seen: seen }
    : { t: run.t, seed: b, seen: mix(seen, prefix(run.t, at.max(to), 0) - prefix(run.t, at.min(to), 0)) };
};
const run = (): string => {
  const done = step({ t: filled(100001, 0), seed: 37, seen: 0 }, 0);
  return `${prefix(done.t, n, 0).show()} ${done.seen.show()}`;
};
export const main: Main = run();
