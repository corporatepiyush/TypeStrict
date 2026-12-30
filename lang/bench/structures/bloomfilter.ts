// A Bloom filter: never says "no" wrongly; says "maybe" wrongly about as often as designed.
import { hash } from "./lib/hash";
const bits = 1048576;
const hashes = 7;
type B = List<Integer<"u64">>;
const place = (x: Int, i: Int): Int => hash(x, i).shiftRight(20).toIntWrapping().and(bits - 1);
const one: Integer<"u64"> = 1;
const bit = (i: Int): Integer<"u64"> => one.shiftLeft(i.and(63));
const add = (f: B, x: Int, i: Int): B => {
  const at = place(x, i);
  return i < hashes ? add(f.update(at.shiftRight(6), (w) => w.or(bit(at))), x, i + 1) : f;
};
const maybe = (f: B, x: Int, i: Int): boolean =>
  hashes <= i || (f.at(place(x, i).shiftRight(6)).and(bit(place(x, i))) !== 0 && maybe(f, x, i + 1));
const fill = (f: B, i: Int): B => i < 100000 ? fill(add(f, i * 3, 0), i + 1) : f;
const run = (): string => {
  const f = fill(filled(16384, 0), 0);
  const missed = range(0, 100000).count((i) => !maybe(f, i * 3, 0));
  const wrong = range(0, 100000).count((i) => maybe(f, i * 3 + 1, 0));
  // 10.5 bits an entry and 7 hashes: about 0.7% are expected to be wrong
  return `missed=${missed.show()} wrong_within_1_percent=${text(wrong < 1000)} some_wrong=${text(wrong > 100)}`;
};
export const main: Main = run();
