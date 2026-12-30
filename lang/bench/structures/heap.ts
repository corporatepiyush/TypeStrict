// A binary heap, smallest first.
import { next, pick, mix } from "./lib/drive";
const up = (h: List<Int>, i: Int): List<Int> => {
  const parent = (i - 1).shiftRight(1).max(0);
  return i <= 0 || h.at(parent) <= h.at(i) ? h : up(h.swap(i, parent), parent);
};
const down = (h: List<Int>, i: Int): List<Int> => {
  const size = h.len();
  const left = i * 2 + 1;
  const right = left + 1;
  const small = left < size && h.at(left) < h.at(i) ? left : i;
  const least = right < size && h.at(right) < h.at(small) ? right : small;
  return least === i ? h : down(h.swap(i, least), least);
};
const push = (h: List<Int>, x: Int): List<Int> => {
  const grown = h.append(x);
  return up(grown, grown.len() - 1);
};
const pop = (h: List<Int>): List<Int> => {
  const last = h.at(h.len() - 1);
  const shorter = h.dropLast();
  return shorter.len() === 0 ? shorter : down(shorter.set(0, last), 0);
};
type Run = { heap: List<Int>; seed: Int; seen: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const removing = seed.shiftRight(3) % 3 === 0 && run.heap.len() > 0;
  const top = removing ? run.heap.at(0) : 0;
  return i < 300000
    ? step({ heap: removing ? pop(run.heap) : push(run.heap, pick(seed, 1000000)), seed: seed, seen: removing ? mix(run.seen, top) : run.seen }, i + 1)
    : run;
};
const run = (): string => {
  const done = step({ heap: list<Int>(), seed: 6, seen: 0 }, 0);
  return `${done.heap.len().show()} ${done.heap.at(0).show()} ${done.seen.show()}`;
};
export const main: Main = run();
