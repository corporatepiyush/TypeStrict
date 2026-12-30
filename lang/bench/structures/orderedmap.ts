// A map that remembers the order in which its keys first arrived.
import { next, pick, mix } from "./lib/drive";
type Item = { place: Int; value: Int };
type M = { items: Dict<Int, Item>; places: Dict<Int, Int>; clock: Int };
const put = (m: M, key: Int, value: Int): M => match(m.items.get(key), {
  some: (old) => ({ items: m.items.set(key, { place: old.value.place, value: value }), places: m.places, clock: m.clock }),
  none: () => ({ items: m.items.set(key, { place: m.clock, value: value }), places: m.places.set(m.clock, key), clock: m.clock + 1 }),
});
const remove = (m: M, key: Int): M => match(m.items.get(key), {
  none: () => m,
  some: (old) => ({ items: m.items.remove(key), places: m.places.remove(old.value.place), clock: m.clock }),
});
type Run = { map_: M; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const key = pick(seed, 3000);
  const removing = seed.shiftRight(3) % 4 === 0;
  return i < 80000
    ? step({ map_: removing ? remove(run.map_, key) : put(run.map_, key, i), seed: seed }, i + 1)
    : run;
};
const run = (): string => {
  const m = step({ map_: { items: dict<Int, Item>(), places: dict<Int, Int>(), clock: 0 }, seed: 81 }, 0).map_;
  const inOrder = m.places.fold(0, (h, _, key) => mix(mix(h, key), m.items.get(key).map((x) => x.value).orElse(0)));
  return `${m.items.size().show()} ${inOrder.show()}`;
};
export const main: Main = run();
