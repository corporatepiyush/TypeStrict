// The built-in immutable List: building, slicing, mapping, sorting and searching.
import { mix } from "./lib/drive";
const build = (n: Int, out: List<Int>): List<Int> => n <= 0 ? out : build(n - 1, out.append(n * 7919 % 10007));
const round = (xs: List<Int>, k: Int, hash: Int): Int => {
  const cut = k * 131 % 5000;
  const moved = xs.drop(cut).concat(xs.take(cut));
  const evens = moved.filter((x) => x % 2 === 0).map((x) => x + k);
  const sorted = moved.take(500).sorted();
  const found = sorted.find((x) => k < x).orElse(-1);
  const next_ = mix(mix(mix(hash, evens.sum()), found), moved.get(cut).orElse(0));
  return k < 300 ? round(moved, k + 1, next_) : next_;
};
const run = (): string => {
  const xs = build(20000, list<Int>());
  return `${xs.len().show()} ${round(xs, 0, 0).show()}`;
};
export const main: Main = run();
