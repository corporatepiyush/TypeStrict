// A hash table with open addressing and linear probing, over lists.
import { next, pick, mix } from "./lib/drive";
const gone = -2;
const vacant = -1;
type H = { keys: List<Int>; values: List<Int>; live: Int; filled: Int };
const fresh_ = (size: Natural): H => ({ keys: filled(size, -1), values: filled(size, 0), live: 0, filled: 0 });
const home = (key: Int, size: Int): Int => key.mulWrapping(-7046029254386353131).shiftRight(20).and(size - 1);
// the slot holding the key, or the first where it could go
const slot = (keys: List<Int>, key: Int, i: Int, spare: Int): Int => {
  const here = keys.at(i);
  const after = (i + 1).and(keys.len() - 1);
  return here === key ? i
    : here === vacant ? (spare < 0 ? i : spare)
    : slot(keys, key, after, here === gone && spare < 0 ? i : spare);
};
const find = (h: H, key: Int): Int => slot(h.keys, key, home(key, h.keys.len()), -1);
const get = (h: H, key: Int): Int => {
  const i = find(h, key);
  return h.keys.at(i) === key ? h.values.at(i) : 0;
};
const put = (h: H, key: Int, value: Int): H => {
  const i = find(h, key);
  const was = h.keys.at(i);
  const out: H = { keys: h.keys.set(i, key), values: h.values.set(i, value), live: was === key ? h.live : h.live + 1, filled: was === vacant ? h.filled + 1 : h.filled };
  return out.keys.len() * 3 < out.filled * 4 ? grow(out) : out;
};
const remove = (h: H, key: Int): H => {
  const i = find(h, key);
  return h.keys.at(i) === key ? { keys: h.keys.set(i, gone), values: h.values, live: h.live - 1, filled: h.filled } : h;
};
const grow = (h: H): H => {
  const size = h.keys.len();
  const bigger = h.live * 2 < size ? size : size * 2;
  return move(h, fresh_(bigger.natural().orElse(16)), 0);
};
const move = (old: H, into: H, i: Int): H => {
  const key = old.keys.get(i).orElse(vacant);
  return i < old.keys.len()
    ? move(old, key >= 0 ? put(into, key, old.values.at(i)) : into, i + 1)
    : into;
};
type Run = { table: H; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const key = pick(seed, 30000);
  const removing = seed.shiftRight(3) % 3 === 0;
  return i < 300000
    ? step({ table: removing ? remove(run.table, key) : put(run.table, key, i), seed: seed }, i + 1)
    : run;
};
const run = (): string => {
  const h = step({ table: fresh_(16), seed: 61 }, 0).table;
  const hash = range(0, 30000).fold(0, (t, k) => mix(t, get(h, k)));
  return `${h.live.show()} ${hash.show()}`;
};
export const main: Main = run();
