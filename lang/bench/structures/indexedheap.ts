// A heap whose entries can be found by name and have their priority changed.
import { next, pick, mix } from "./lib/drive";
type H = { heap: List<Int>; place: List<Int>; priority: List<Int> };
const nowhere = -1;
const less = (h: H, i: Int, j: Int): boolean => {
  const a = h.heap.at(i);
  const b = h.heap.at(j);
  const pa = h.priority.at(a);
  const pb = h.priority.at(b);
  return pa < pb || (pa === pb && a < b);
};
const exchange = (h: H, i: Int, j: Int): H => {
  const a = h.heap.at(i);
  const b = h.heap.at(j);
  return { heap: h.heap.set(i, b).set(j, a), place: h.place.set(a, j).set(b, i), priority: h.priority };
};
const up = (h: H, i: Int): H => {
  const p = (i - 1).shiftRight(1).max(0);
  return i > 0 && less(h, i, p) ? up(exchange(h, i, p), p) : h;
};
const down = (h: H, i: Int): H => {
  const size = h.heap.len();
  const left = i * 2 + 1;
  const right = left + 1;
  const small = left < size && less(h, left, i) ? left : i;
  const least = right < size && less(h, right, small) ? right : small;
  return least === i ? h : down(exchange(h, i, least), least);
};
const set = (h: H, name: Int, priority: Int): H => {
  const at = h.place.at(name);
  const priorities = h.priority.set(name, priority);
  return at === nowhere ? add({ heap: h.heap, place: h.place, priority: priorities }, name)
    : down(up({ heap: h.heap, place: h.place, priority: priorities }, at), at);
};
const add = (h: H, name: Int): H => {
  const at = h.heap.len();
  return up({ heap: h.heap.append(name), place: h.place.set(name, at), priority: h.priority }, at);
};
const pop = (h: H): H => {
  const top = h.heap.at(0);
  const last = h.heap.len() - 1;
  const moved = exchange(h, 0, last);
  return down({ heap: moved.heap.dropLast(), place: moved.place.set(top, nowhere), priority: moved.priority }, 0);
};
type Run = { h: H; seed: Int; seen: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const removing = seed.shiftRight(3) % 4 === 0 && run.h.heap.len() > 0;
  const top = removing ? run.h.heap.at(0) : 0;
  const seen = removing ? mix(mix(run.seen, top), run.h.priority.at(top)) : run.seen;
  return i < 200000
    ? step({ h: removing ? pop(run.h) : set(run.h, pick(seed, 5000), seed.shiftRight(5) % 100000), seed: seed, seen: seen }, i + 1)
    : run;
};
const run = (): string => {
  const done = step({ h: { heap: list<Int>(), place: filled(5000, -1), priority: filled(5000, 0) }, seed: 10, seen: 0 }, 0);
  return `${done.h.heap.len().show()} ${done.seen.show()}`;
};
export const main: Main = run();
