// A count-min sketch: counts that are never too low, and too high by little.
import { hash } from "./lib/hash";
import { next, pick, mix } from "./lib/drive";
const width = 8192;
const depth = 4;
type S = List<Int>;
const cell = (x: Int, row: Int): Int => row * width + hash(x, row).shiftRight(25).toIntWrapping().and(width - 1);
const add = (s: S, x: Int, row: Int): S => row < depth ? add(s.update(cell(x, row), (c) => c + 1), x, row + 1) : s;
const estimate = (s: S, x: Int, row: Int, best: Int): Int => row < depth ? estimate(s, x, row + 1, best.min(s.at(cell(x, row)))) : best;
// a skewed stream: small keys are common
const key = (seed: Int): Int => (pick(seed, 5000) * pick(next(seed), 100)).shiftRight(6);
type Run = { sketch: S; exact: List<Int>; seed: Int };
const step = (run: Run, i: Int): Run => {
  const seed = next(run.seed);
  const x = key(seed);
  return i < 200000 ? step({ sketch: add(run.sketch, x, 0), exact: run.exact.update(x, (c) => c + 1), seed: next(seed) }, i + 1) : run;
};
type Check = { total: Int; distinct: Int; under: Int; far: Int; hash_: Int };
const check = (run: Run, x: Int, c: Check): Check => {
  const more = x < 8000;
  const real = more ? run.exact.at(x) : 0;
  const guess = more ? estimate(run.sketch, x, 0, 1000000000) : 0;
  return more
    ? check(run, x + 1, { total: c.total + real, distinct: real > 0 ? c.distinct + 1 : c.distinct, under: guess < real ? c.under + 1 : c.under, far: guess - real > 200 ? c.far + 1 : c.far, hash_: mix(c.hash_, real) })
    : c;
};
const run = (): string => {
  const done = step({ sketch: filled(32768, 0), exact: filled(8000, 0), seed: 43 }, 0);
  const c = check(done, 0, { total: 0, distinct: 0, under: 0, far: 0, hash_: 0 });
  return `total=${c.total.show()} distinct=${c.distinct.show()} exact=${c.hash_.show()} under=${c.under.show()} within=${text(c.far < 10)}`;
};
export const main: Main = run();
