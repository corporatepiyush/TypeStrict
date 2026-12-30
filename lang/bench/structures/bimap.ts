// A one-to-one map, looked up from either side.
import { next, pick, mix } from "./lib/drive";
type B = { forward: Dict<Int, Int>; back: Dict<Int, Int> };
const unbind = (b: B, key: Int): B => match(b.forward.get(key), {
  none: () => b,
  some: (v) => ({ forward: b.forward.remove(key), back: b.back.remove(v.value) }),
});
const bind_ = (b: B, key: Int, value: Int): B => {
  // whoever had the value before gives it up
  const freed = match(b.back.get(value), { none: () => unbind(b, key), some: (k) => unbind(unbind(b, key), k.value) });
  return { forward: freed.forward.set(key, value), back: freed.back.set(value, key) };
};
type Run = { map_: B; seed: Int };
const step = (run: Run, i: Int): Run => {
  const a = next(run.seed);
  const c = next(a);
  const key = pick(a, 4000);
  const value = pick(c, 4000);
  return i < 50000
    ? step({ map_: c.shiftRight(3) % 5 === 0 ? unbind(run.map_, key) : bind_(run.map_, key, value), seed: c }, i + 1)
    : run;
};
const run = (): string => {
  const b = step({ map_: { forward: dict<Int, Int>(), back: dict<Int, Int>() }, seed: 71 }, 0).map_;
  const forward = b.forward.fold(0, (h, k, v) => mix(mix(h, k), v));
  const back = b.back.fold(0, (h, v, k) => mix(mix(h, v), k));
  return `${b.forward.size().show()} ${b.back.size().show()} ${forward.show()} ${back.show()}`;
};
export const main: Main = run();
