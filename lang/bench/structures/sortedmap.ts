// A sorted map: updates, then nearest-key and range queries.
import { next, pick, mix } from "./lib/drive";
type Run = { map_: Dict<Int, Int>; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const key = pick(seed, 100003);
  const removing = seed.shiftRight(3) % 4 === 0;
  return i < 60000
    ? step({ map_: removing ? run.map_.remove(key) : run.map_.set(key, run.map_.get(key).orElse(0) + 1), seed: seed }, i + 1)
    : run;
};
const probe = (m: Dict<Int, Int>, i: Int, hash: Int): Int => {
  const at = i * 37 % 100103;
  const floor = m.floorKey(at).orElse(-1);
  const ceiling = m.ceilingKey(at).orElse(-1);
  const inside = m.keysBetween(at, at + 50).fold(0, (t, k) => t + m.get(k).orElse(0));
  return i < 3000 ? probe(m, i + 1, mix(mix(mix(hash, floor), ceiling), inside)) : hash;
};
const run = (): string => {
  const done = step({ map_: dict<Int, Int>(), seed: 9 }, 0).map_;
  const total = done.fold(0, (t, k, v) => mix(t, k + v));
  return `${done.size().show()} ${done.firstKey().orElse(-1).show()} ${done.lastKey().orElse(-1).show()} ${total.show()} ${probe(done, 0, 0).show()}`;
};
export const main: Main = run();
