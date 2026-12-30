// A set of integers held as disjoint ranges that never touch.
import { next, pick } from "./lib/drive";
type S = Dict<Int, Int>; // start to end, the end not included
const endOf = (s: S, start: Int): Int => s.get(start).orElse(0);
const add = (s: S, from: Int, to: Int): S => {
  // the range before may reach into this one
  const low = match(s.floorKey(from), { none: () => from, some: (k) => from <= endOf(s, k.value) ? k.value : from });
  const inside = s.keysBetween(low, to);
  const high = inside.fold(to, (h, k) => h.max(endOf(s, k)));
  return inside.fold(s, (acc: S, k) => acc.remove(k)).set(low, high);
};
const remove = (s: S, from: Int, to: Int): S => {
  const low = match(s.floorKey(from), { none: () => from, some: (k) => from < endOf(s, k.value) ? k.value : from });
  const hit = s.keysBetween(low, to - 1);
  return hit.fold(s, (acc: S, k) => cutOne(acc, k, endOf(s, k), from, to));
};
const cutOne = (s: S, start: Int, end: Int, from: Int, to: Int): S => {
  const without = s.remove(start);
  const left = start < from ? without.set(start, from.min(end)) : without;
  return to < end ? left.set(to.max(start), end) : left;
};
const contains = (s: S, x: Int): boolean => match(s.floorKey(x), { none: () => false, some: (k) => x < endOf(s, k.value) });
type Run = { set_: S; seed: Int };
const step = (run: Run, i: Int): Run => {
  const a = next(run.seed);
  const b = next(a);
  const from = pick(a, 199000);
  const to = from + (pick(b, 400) + 1);
  return i < 20000
    ? step({ set_: b.shiftRight(3) % 3 === 0 ? remove(run.set_, from, to) : add(run.set_, from, to), seed: b }, i + 1)
    : run;
};
const run = (): string => {
  const s = step({ set_: dict<Int, Int>(), seed: 31 }, 0).set_;
  const size = s.fold(0, (t, start, end) => t + (end - start));
  const hits = range(0, 20000).count((i) => contains(s, i * 11 % 200000));
  return `${s.size().show()} ${size.show()} ${hits.show()}`;
};
export const main: Main = run();
