// A min-max heap: both ends of a priority queue in one array. Even levels hold minima.
import { next, pick, mix } from "./lib/drive";
type A = List<Int>;
const level = (i: Int): Int => i + 1 < 2 ? 0 : level((i + 1).shiftRight(1) - 1) + 1;
const onMin = (i: Int): boolean => level(i) % 2 === 0;
const parentOf = (i: Int): Int => (i - 1).shiftRight(1).max(0);
// whether a should stand above b on a level of this kind
const better = (min: boolean, a: Int, b: Int): boolean => min ? a < b : b < a;

const climb = (h: A, i: Int, min: boolean): A => {
  const grand = parentOf(parentOf(i));
  return i >= 3 && better(min, h.at(i), h.at(grand)) ? climb(h.swap(i, grand), grand, min) : h;
};
const settle = (h: A, i: Int): A => {
  const min = onMin(i);
  const p = parentOf(i);
  return i === 0 ? h : better(!min, h.at(i), h.at(p)) ? climb(h.swap(i, p), p, !min) : climb(h, i, min);
};
// the best of the children and grandchildren of i
const bestBelow = (h: A, i: Int, min: boolean): Int => {
  const first = i * 2 + 1;
  const grand = i * 4 + 3;
  const c = choose_(h, choose_(h, first, first + 1, min), grand, min);
  return choose_(h, choose_(h, choose_(h, c, grand + 1, min), grand + 2, min), grand + 3, min);
};
const choose_ = (h: A, a: Int, b: Int, min: boolean): Int => b < h.len() && better(min, h.at(b), h.at(a)) ? b : a;
const trickle = (h: A, i: Int, min: boolean): A => {
  const first = i * 2 + 1;
  const m = h.len() <= first ? i : bestBelow(h, i, min);
  return m === i || !better(min, h.at(m), h.at(i)) ? h : sink(h.swap(m, i), i, m, min);
};
const sink = (h: A, i: Int, m: Int, min: boolean): A => {
  const grandchild = (4) * i + 3 <= m;
  const p = parentOf(m);
  return grandchild ? trickle(better(min, h.at(p), h.at(m)) ? h.swap(m, p) : h, m, min) : h;
};
const push = (h: A, x: Int): A => {
  const grown = h.append(x);
  return settle(grown, grown.len() - 1);
};
const maxIndex = (h: A): Int => h.len() <= 1 ? 0 : h.len() === 2 || h.at(2) <= h.at(1) ? 1 : 2;
const removeAt = (h: A, i: Int): A => {
  const last = h.at(h.len() - 1);
  const shorter = h.dropLast();
  return i < shorter.len() ? trickle(shorter.set(i, last), i, onMin(i)) : shorter;
};
type Run = { heap: A; seed: Int; seen: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const what = seed.shiftRight(3) % 4;
  const full = run.heap.len() > 0;
  const at = what === 0 ? 0 : maxIndex(run.heap);
  const removing = what <= 1 && full;
  const taken = removing ? run.heap.at(at) : 0;
  return i < 200000
    ? step({ heap: removing ? removeAt(run.heap, at) : push(run.heap, pick(seed, 1000000)), seed: seed, seen: removing ? mix(run.seen, taken) : run.seen }, i + 1)
    : run;
};
const run = (): string => {
  const done = step({ heap: list<Int>(), seed: 8, seen: 0 }, 0);
  const low = done.heap.at(0);
  const high = done.heap.at(maxIndex(done.heap));
  return `${done.heap.len().show()} ${low.show()} ${high.show()} ${done.seen.show()}`;
};
export const main: Main = run();
