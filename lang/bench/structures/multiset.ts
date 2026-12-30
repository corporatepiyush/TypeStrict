// A multiset: each element with how many times it is there.
import { next, pick, mix } from "./lib/drive";
type Bag = { counts: Dict<Int, Int>; total: Int };
const add = (b: Bag, x: Int, times: Int): Bag =>
  ({ counts: b.counts.set(x, b.counts.get(x).orElse(0) + times), total: b.total + times });
const removeOne = (b: Bag, x: Int): Bag => match(b.counts.get(x), {
  none: () => b,
  some: (n) => ({ counts: n.value <= 1 ? b.counts.remove(x) : b.counts.set(x, n.value - 1), total: b.total - 1 }),
});
type Run = { bag: Bag; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const key = pick(seed, 2000);
  const what = seed.shiftRight(3) % 3;
  return i < 100000
    ? step({ bag: what === 0 ? removeOne(run.bag, key) : add(run.bag, key, what), seed: seed }, i + 1)
    : run;
};
const run = (): string => {
  const bag = step({ bag: { counts: dict<Int, Int>(), total: 0 }, seed: 3 }, 0).bag;
  const hash = bag.counts.fold(0, (h, k, v) => mix(mix(h, k), v));
  const top = bag.counts.fold(0, (m, _, v) => m.max(v));
  return `${bag.total.show()} ${bag.counts.size().show()} ${top.show()} ${hash.show()}`;
};
export const main: Main = run();
