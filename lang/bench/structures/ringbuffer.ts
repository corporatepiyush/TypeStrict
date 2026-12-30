// A buffer of fixed size that overwrites the oldest entry.
import { next, pick, mix } from "./lib/drive";
type R = { slots: List<Int>; written: Int; total: Int };
const write = (r: R, x: Int): R => {
  const at = r.written % 1024;
  const old = r.written >= 1024 ? r.slots.at(at) : 0;
  return { slots: r.slots.set(at, x), written: r.written + 1, total: r.total + x - old };
};
type Run = { r: R; seed: Int; seen: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const r = write(run.r, pick(seed, 1000));
  return i < 1000000 ? step({ r: r, seed: seed, seen: mix(run.seen, r.total) }, i + 1) : run;
};
const run = (): string => {
  const done = step({ r: { slots: filled(1024, 0), written: 0, total: 0 }, seed: 4, seen: 0 }, 0);
  return `${done.r.written.show()} ${done.r.total.show()} ${done.seen.show()}`;
};
export const main: Main = run();
