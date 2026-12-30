// A sparse array as a radix tree with 64 slots a node (the shape of Linux's XArray).
import { next, mix } from "./lib/drive";
type X =
  | { tag: "empty" }
  | { tag: "value"; v: Int }
  | { tag: "node"; used: Int; slots: List<X> };
const empty: X = { tag: "empty" };
const width = 64;
const fresh_: List<X> = range(0, width).map((_) => empty);
const slotOf = (index: Int, shift: Int): Int => index.shiftRight(shift).and(63);
const slot = (slots: List<X>, i: Int): X => slots.get(i).orElse(empty);
const isEmpty = (x: X): boolean => match(x, { empty: () => true, _: () => false });
const replace = (xs: List<X>, i: Int, x: X): List<X> => xs.set(i, x);
// indexes below 2^30: five levels
const top = 24;

const get = (x: X, index: Int, shift: Int): Int => match(x, {
  empty: () => -1,
  value: (w) => w.v,
  node: (n) => get(slot(n.slots, slotOf(index, shift)), index, shift - 6),
});
const set = (x: X, index: Int, shift: Int, v: Int): X => match(x, {
  empty: () => shift < 0 ? { tag: "value", v: v } : under(fresh_, 0, index, shift, v),
  value: (_) => ({ tag: "value", v: v }),
  node: (n) => under(n.slots, n.used, index, shift, v),
});
const under = (slots: List<X>, used: Int, index: Int, shift: Int, v: Int): X => {
  const i = slotOf(index, shift);
  const old = slot(slots, i);
  return { tag: "node", used: isEmpty(old) ? used + 1 : used, slots: replace(slots, i, set(old, index, shift - 6, v)) };
};
const erase = (x: X, index: Int, shift: Int): X => match(x, {
  node: (n) => {
    const i = slotOf(index, shift);
    const old = slot(n.slots, i);
    const after = erase(old, index, shift - 6);
    const used = !isEmpty(old) && isEmpty(after) ? n.used - 1 : n.used;
    return used === 0 ? empty : { tag: "node", used: used, slots: replace(n.slots, i, after) };
  },
  _: () => empty,
});
type Run = { array: X; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const clustered = seed.shiftRight(8) % 50000;
  const index = seed.shiftRight(4) % 3 === 0 ? clustered * 20011 : clustered;
  const removing = seed.shiftRight(3) % 4 === 0;
  return i < 60000
    ? step({ array: removing ? erase(run.array, index, top) : set(run.array, index, top, i), seed: seed }, i + 1)
    : run;
};
const run = (): string => {
  const a = step({ array: empty, seed: 51 }, 0).array;
  const near = range(0, 50000).fold(0, (h, i) => mix(h, get(a, i, top) + 1));
  const far = range(0, 50000).fold(0, (h, i) => mix(h, get(a, i * 20011, top) + 1));
  return `${near.show()} ${far.show()}`;
};
export const main: Main = run();
