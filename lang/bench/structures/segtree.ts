// A segment tree with lazy propagation: add to a range, ask for a range's sum and maximum.
import { next, pick, mix } from "./lib/drive";
const n = 65536;
type S = { sum_: List<Int>; top: List<Int>; lazy: List<Int> };
const give = (s: S, node: Int, length: Int, d: Int): S => ({
  sum_: s.sum_.update(node, (x) => x + d * length),
  top: s.top.update(node, (x) => x + d),
  lazy: s.lazy.update(node, (x) => x + d),
});
const push = (s: S, node: Int, length: Int): S => {
  const d = s.lazy.at(node);
  const half = length.shiftRight(1);
  return d === 0 ? s : clear(give(give(s, node * 2, half, d), node * 2 + 1, half, d), node);
};
const clear = (s: S, node: Int): S => ({ sum_: s.sum_, top: s.top, lazy: s.lazy.set(node, 0) });
const pull = (s: S, node: Int): S => {
  const l = node * 2;
  const r = l + 1;
  const total = s.sum_.at(l) + s.sum_.at(r);
  const best = s.top.at(l).max(s.top.at(r));
  return { sum_: s.sum_.set(node, total), top: s.top.set(node, best), lazy: s.lazy };
};
const update = (s: S, node: Int, low: Int, high: Int, from: Int, to: Int, d: Int): S => {
  const length = high - low;
  const middle = (low + high).shiftRight(1).max(0);
  return to <= low || high <= from ? s
    : from <= low && high <= to ? give(s, node, length, d)
    : pull(update(update(push(s, node, length), node * 2, low, middle, from, to, d), node * 2 + 1, middle, high, from, to, d), node);
};
type Asked = { s: S; total: Int; best: Int };
const query = (a: Asked, node: Int, low: Int, high: Int, from: Int, to: Int): Asked => {
  const middle = (low + high).shiftRight(1).max(0);
  return to <= low || high <= from ? a
    : from <= low && high <= to ? { s: a.s, total: a.total + a.s.sum_.at(node), best: a.best.max(a.s.top.at(node)) }
    : split(a, node, high - low, low, middle, high, from, to);
};
const split = (a: Asked, node: Int, length: Int, low: Int, middle: Int, high: Int, from: Int, to: Int): Asked => {
  const pushed: Asked = { s: push(a.s, node, length), total: a.total, best: a.best };
  return query(query(pushed, node * 2, low, middle, from, to), node * 2 + 1, middle, high, from, to);
};
type Run = { s: S; seed: Int; seen: Int };
const step = (run: Run, i: Int): Run => {
  const a = next(run.seed);
  const b = next(a);
  const x = pick(a, 65536);
  const y = pick(b, 65536);
  const from = x.min(y);
  const to = x.max(y) + 1;
  return i < 20000
    ? step(a.shiftRight(3) % 2 === 0
        ? { s: update(run.s, 1, 0, n, from, to, pick(a, 100)), seed: b, seen: run.seen }
        : asked(query({ s: run.s, total: 0, best: 0 }, 1, 0, n, from, to), b, run.seen), i + 1)
    : run;
};
const asked = (a: Asked, seed: Int, seen: Int): Run => ({ s: a.s, seed: seed, seen: mix(mix(seen, a.total % 1000000007), a.best) });
const run = (): string => {
  const size: Natural = 131072;
  const done = step({ s: { sum_: filled(size, 0), top: filled(size, 0), lazy: filled(size, 0) }, seed: 39, seen: 0 }, 0);
  return done.seen.show();
};
export const main: Main = run();
