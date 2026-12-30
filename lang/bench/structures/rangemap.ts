// Ranges to values, never overlapping: assigning a range cuts whatever it covers.
import { next, pick, mix } from "./lib/drive";
type Span = { end: Int; value: Int };
type M = Dict<Int, Span>;
const spanAt = (m: M, start: Int): Span => m.get(start).orElse({ end: 0, value: 0 });
// make `at` a boundary, splitting the range that runs across it
const cut = (m: M, at: Int): M => match(m.floorKey(at), {
  none: () => m,
  some: (start) => {
    const s = spanAt(m, start.value);
    return start.value < at && at < s.end ? m.set(start.value, { end: at, value: s.value }).set(at, s) : m;
  },
});
const assign = (m: M, from: Int, to: Int, value: Int): M =>
  cut(cut(m, from), to).keysBetween(from, to - 1).fold(cut(cut(m, from), to), (acc: M, k) => acc.remove(k)).set(from, { end: to, value: value });
const at = (m: M, x: Int): Int => match(m.floorKey(x), {
  none: () => -1,
  some: (start) => {
    const s = spanAt(m, start.value);
    return x < s.end ? s.value : -1;
  },
});
type Run = { map_: M; seed: Int };
const step = (run: Run, i: Int): Run => {
  const a = next(run.seed);
  const b = next(a);
  const from = pick(a, 999000);
  const length = pick(b, 997) + 1;
  return i < 20000 ? step({ map_: assign(run.map_, from, from + length, i), seed: b }, i + 1) : run;
};
const probe = (m: M, i: Int, hash: Int): Int =>
  i < 50000 ? probe(m, i + 1, mix(hash, at(m, i * 7919 % 1000000) + 1)) : hash;
const run = (): string => {
  const m = step({ map_: dict<Int, Span>(), seed: 21 }, 0).map_;
  const covered = m.fold(0, (t, start, s) => t + (s.end - start));
  return `${covered.show()} ${probe(m, 0, 0).show()}`;
};
export const main: Main = run();
