// A suffix array by prefix doubling, then substring counts by binary search.
import { word } from "./lib/words";
import { mix } from "./lib/drive";
const build = (i: Int, out: List<string>): List<string> => i < 3000 ? build(i + 1, out.append(word(i))) : out;

// ranks so far, by position; -1 past the end
const rankAt = (rank: List<Int>, i: Int): Int => i < rank.len() ? rank.at(i) : -1;
const scale = 1000000;
type Order = { order: List<Int>; rank: List<Int>; classes: Int };
const rerank = (sorted: List<Int>, keys: List<Int>, rank: List<Int>, i: Int, classes: Int): Order => {
  const at = sorted.get(i).orElse(0);
  const before = sorted.get(i - 1).orElse(0);
  const new_ = i === 0 || keys.at(at) !== keys.at(before);
  const c = new_ ? classes + 1 : classes;
  return i < sorted.len() ? rerank(sorted, keys, rank.set(at, c), i + 1, c) : { order: sorted, rank: rank, classes: classes };
};
const fillKeys = (keys: List<Int>, rank: List<Int>, k: Int, i: Int): List<Int> =>
  i < keys.len() ? fillKeys(keys.set(i, rank.at(i) * scale + rankAt(rank, i + k) + 1), rank, k, i + 1) : keys;
const double = (rank: List<Int>, k: Int): Order => {
  const n = rank.len();
  const keys = fillKeys(filled(n.natural().orElse(0), 0), rank, k, 0);
  // one integer to sort: the pair of ranks, then the position
  const sorted = range(0, n).map((i) => keys.at(i) * 100000 + i).sorted().map((x) => x % 100000);
  const next_ = rerank(sorted, keys, rank, 0, 0);
  return next_.classes < n && k < n ? double(next_.rank, k * 2) : next_;
};
const suffix = (text: Bytes, at: Int, length: Int): Bytes => text.slice(at, at + length);
const compare = (a: Bytes, b: Bytes, i: Int): Int => {
  const x = a.at(i).orElse(-1);
  const y = b.at(i).orElse(-1);
  return x < y ? -1 : y < x ? 1 : x < 0 ? 0 : compare(a, b, i + 1);
};
// the first suffix not below the pattern, or above every string that starts with it
const bound = (text: Bytes, order: List<Int>, pattern: Bytes, above: boolean, low: Int, high: Int): Int => {
  const middle = (low + high).shiftRight(1).max(0);
  const c = low < high ? compare(suffix(text, order.get(middle).orElse(0), pattern.length()), pattern, 0) : 0;
  const goRight = c < 0 || (above && c === 0);
  return high <= low ? low : goRight ? bound(text, order, pattern, above, middle + 1, high) : bound(text, order, pattern, above, low, middle);
};
const occurrences = (text: Bytes, order: List<Int>, pattern: string): Int => {
  const p = utf8(pattern);
  return bound(text, order, p, true, 0, order.len()) - bound(text, order, p, false, 0, order.len());
};
const run = (): string => {
  const text = utf8(join(build(0, list<string>()), " "));
  const n = text.length();
  const first = generate(n.natural().orElse(0), (i) => text.at(i).orElse(0));
  const result = double(first, 1);
  const hash = result.order.take(2000).fold(0, mix);
  const patterns = list("ka", "karo", "shita", "preter", "zzzz", "o s", "ing ");
  return `${n.show()} ${hash.show()} ${join(patterns.map((p) => occurrences(text, result.order, p).show()), " ")}`;
};
export const main: Main = run();
