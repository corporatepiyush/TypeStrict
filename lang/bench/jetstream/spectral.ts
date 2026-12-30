// Spectral norm: a matrix never stored, multiplied into vectors. Floating point in tight loops.
const size = 400;
const entry = (i: Int, j: Int): number => 1.0 / (((i + j) * (i + j + 1) / 2 + i + 1).toFloat());
const times = (v: List<number>): List<number> =>
  range(0, size).map((i) => range(0, size).fold(0.0, (sum, j) => sum + entry(i, j) * v.at(j)));
const transposed = (v: List<number>): List<number> =>
  range(0, size).map((i) => range(0, size).fold(0.0, (sum, j) => sum + entry(j, i) * v.at(j)));
const twice = (v: List<number>): List<number> => transposed(times(v));
const power = (u: List<number>, k: Int): [List<number>, List<number>] => {
  const v = twice(u);
  return k <= 1 ? [u, v] : power(twice(v), k - 1);
};
const dot = (a: List<number>, b: List<number>): number => a.enumerate().fold(0.0, (sum, e) => sum + e.item * b.at(e.index));
const last = power(range(0, size).map((_) => 1.0), 10);
export const main: Main = print((dot(last[0], last[1]) / dot(last[1], last[1])).sqrt().toFixed(9));
