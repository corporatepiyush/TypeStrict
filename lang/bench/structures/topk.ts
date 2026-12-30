// The k largest of a stream, with a heap of size k whose smallest is on top.
import { next, mix } from "./lib/drive";
const k = 100;
const down = (h: List<Int>, i: Int): List<Int> => {
  const size = h.len();
  const left = i * 2 + 1;
  const right = left + 1;
  const small = left < size && h.at(left) < h.at(i) ? left : i;
  const least = right < size && h.at(right) < h.at(small) ? right : small;
  return least === i ? h : down(h.swap(i, least), least);
};
const up = (h: List<Int>, i: Int): List<Int> => {
  const parent = (i - 1).shiftRight(1).max(0);
  return i <= 0 || h.at(parent) <= h.at(i) ? h : up(h.swap(i, parent), parent);
};
const offer = (h: List<Int>, x: Int): List<Int> => h.len() < k
  ? append_(h, x)
  : h.at(0) < x ? down(h.set(0, x), 0) : h;
const append_ = (h: List<Int>, x: Int): List<Int> => {
  const grown = h.append(x);
  return up(grown, grown.len() - 1);
};
const feed = (h: List<Int>, seed: Int, i: Int): List<Int> => {
  const after = next(seed);
  return i < 2000000 ? feed(offer(h, after.shiftRight(3) % 1000000007), after, i + 1) : h;
};
const run = (): string => {
  const top = feed(list<Int>(), 12, 0).sorted();
  return `${top.len().show()} ${top.at(0).show()} ${top.fold(0, mix).show()}`;
};
export const main: Main = run();
