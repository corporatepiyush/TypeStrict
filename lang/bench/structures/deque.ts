// A double-ended queue in a ring that doubles when full.
import { next, mix } from "./lib/drive";
type Q = { ring: List<Int>; head: Int; size: Int };
const wrap = (q: Q, i: Int): Int => i.and(q.ring.len() - 1);
const grow = (q: Q): Q => {
  const bigger = (q.ring.len() * 2).natural().orElse(16);
  const ring = generate(bigger, (i) => i < q.size ? q.ring.at(wrap(q, q.head + i)) : 0);
  return { ring: ring, head: 0, size: q.size };
};
const room = (q: Q): Q => q.size === q.ring.len() ? grow(q) : q;
const pushBack = (q: Q, x: Int): Q => {
  const r = room(q);
  const at = wrap(r, r.head + r.size);
  return { ring: r.ring.set(at, x), head: r.head, size: r.size + 1 };
};
const pushFront = (q: Q, x: Int): Q => {
  const r = room(q);
  const at = wrap(r, r.head + r.ring.len() - 1);
  return { ring: r.ring.set(at, x), head: at, size: r.size + 1 };
};
const popBack = (q: Q): Q => q.size === 0 ? q : { ring: q.ring, head: q.head, size: q.size - 1 };
const popFront = (q: Q): Q => q.size === 0 ? q : { ring: q.ring, head: wrap(q, q.head + 1), size: q.size - 1 };
const front = (q: Q): Int => q.size === 0 ? -1 : q.ring.at(q.head);
const back = (q: Q): Int => q.size === 0 ? -1 : q.ring.at(wrap(q, q.head + q.size - 1));
type Run = { q: Q; seed: Int; seen: Int };
const one = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const what = seed.shiftRight(8) % 7;
  const q = what <= 1 ? pushBack(run.q, i) : what <= 3 ? pushFront(run.q, i) : what === 4 ? popBack(run.q) : what === 5 ? popFront(run.q) : run.q;
  return { q: q, seed: seed, seen: mix(mix(run.seen, front(q)), back(q)) };
};
const step = (run: Run, i: Int): Run => i < 1000000 ? step(one(run, i), i + 1) : run;
const run = (): string => {
  const done = step({ q: { ring: filled(16, 0), head: 0, size: 0 }, seed: 2, seen: 0 }, 0);
  return `${done.q.size.show()} ${done.seen.show()}`;
};
export const main: Main = run();
