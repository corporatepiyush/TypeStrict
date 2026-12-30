// HyperLogLog: how many different things, within a few per cent, in 4096 bytes.
import { hash } from "./lib/hash";
import { next, pick } from "./lib/drive";
const one_: Integer<"u64"> = 1;
const p = 12;
const registers = 4096;
type H = List<Int>;
const zeros = (w: Integer<"u64">, n: Int): Int =>
  n >= 52 || w.and(one_.shiftLeft((51) - n)) !== 0 ? n : zeros(w, n + 1);
const add = (h: H, x: Int): H => {
  const v = hash(x, 5);
  const at = v.shiftRight((64) - p).toIntWrapping();
  const rank = zeros(v, 0) + 1;
  return h.update(at, (old) => old.max(rank));
};
const estimate = (h: H): number => {
  const m = registers.toFloat();
  const total = h.fold(0.0, (t, r) => t + (2.0).pow(0 - r.toFloat()));
  const raw = (0.7213 / (1 + 1.079 / m)) * m * m / total;
  const empty = h.fold(0, (n, r) => r === 0 ? n + 1 : n);
  return raw < 2.5 * m && empty > 0 ? m * (m / empty.toFloat()).log() : raw;
};
const close = (h: H, exact: Int): boolean => (estimate(h) - exact.toFloat()).abs() < 0.05 * exact.toFloat();
type Run = { sketch: H; seen: Dict<Int, Unit>; seed: Int; report: string };
const step = (run: Run, i: Int): Run => i < 200000 ? step(one(run, i), i + 1) : run;
const one = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const x = pick(seed, 60000) + pick(next(seed), 3) * 100000;
  const report = run.report;
  const seen = run.seen.set(x, unit);
  const sketch = add(run.sketch, x);
  // every 50,000 items, how close is the estimate?
  const note = i % 50000 === 49999 ? `${report} ${seen.size().show()}:${text(close(sketch, seen.size()))}` : report;
  return { sketch: sketch, seen: seen, seed: next(seed), report: note };
};
const run = (): string => step({ sketch: filled(4096, 0), seen: dict<Int, Unit>(), seed: 47, report: "" }, 0).report;
export const main: Main = run().trim();
