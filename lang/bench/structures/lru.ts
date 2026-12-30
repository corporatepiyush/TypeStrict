// A cache that keeps the most recently used entries.
import { next, pick, mix } from "./lib/drive";
type Item = { used: Int; value: Int };
type Cache = { items: Dict<Int, Item>; age: Dict<Int, Int>; clock: Int; hits: Int; misses: Int };
const capacity = 1000;
const touch = (c: Cache, key: Int, old: Int, value: Int, hit: boolean): Cache => ({
  items: c.items.set(key, { used: c.clock, value: value }),
  age: c.age.remove(old).set(c.clock, key),
  clock: c.clock + 1,
  hits: hit ? c.hits + 1 : c.hits,
  misses: hit ? c.misses : c.misses + 1,
});
const evict = (c: Cache): Cache => match(c.age.firstKey(), {
  none: () => c,
  some: (oldest) => ({ items: c.items.remove(c.age.get(oldest.value).orElse(-1)), age: c.age.remove(oldest.value), clock: c.clock, hits: c.hits, misses: c.misses }),
});
const access = (c: Cache, key: Int): Cache => match(c.items.get(key), {
  some: (e) => touch(c, key, e.value.used, e.value.value, true),
  none: () => touch(c.items.size() < capacity ? c : evict(c), key, -1, key * key, false),
});
type Run = { cache: Cache; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  // most requests go to a small set of keys
  const hot = seed.shiftRight(4) % 10 < 8;
  const key = hot ? pick(seed, 900) : pick(seed, 20000);
  return i < 200000 ? step({ cache: access(run.cache, key), seed: seed }, i + 1) : run;
};
const run = (): string => {
  const c = step({ cache: { items: dict<Int, Item>(), age: dict<Int, Int>(), clock: 0, hits: 0, misses: 0 }, seed: 91 }, 0).cache;
  const held = c.age.fold(0, (h, _, key) => mix(h, key));
  return `${c.hits.show()} ${c.misses.show()} ${c.items.size().show()} ${held.show()}`;
};
export const main: Main = run();
