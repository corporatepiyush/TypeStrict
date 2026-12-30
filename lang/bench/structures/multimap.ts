// A multimap: each key with every value given it, in the order given.
import { next, pick, mix } from "./lib/drive";
type M = Dict<Int, List<Int>>;
const add = (m: M, k: Int, v: Int): M => m.set(k, m.get(k).orElse(list<Int>()).append(v));
const removeValue = (m: M, k: Int, v: Int): M => match(m.get(k), {
  none: () => m,
  some: (values) => {
    const left = values.value.filter((x) => x !== v);
    return left.len() === 0 ? m.remove(k) : m.set(k, left);
  },
});
type Run = { map_: M; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const key = pick(seed, 3000);
  const value = seed.shiftRight(5) % 17;
  const removing = seed.shiftRight(3) % 5 === 0;
  return i < 60000
    ? step({ map_: removing ? removeValue(run.map_, key, value) : add(run.map_, key, value), seed: seed }, i + 1)
    : run;
};
const run = (): string => {
  const m = step({ map_: dict<Int, List<Int>>(), seed: 5 }, 0).map_;
  const count = m.fold(0, (t, _, vs) => t + vs.len());
  const hash = m.fold(0, (h, k, vs) => vs.fold(mix(h, k), mix));
  return `${m.size().show()} ${count.show()} ${hash.show()}`;
};
export const main: Main = run();
