// Over lists of numbers these are compute kernels: straight loops over the flat array, shared
// out over the processors when it is long. Grids of floats keep their shape in the type.
const n: Natural = 1000000;
const xs = range(0, n).map((i) => i.toFloat());
const id3 = gridOf(3, 3, (i, j) => i === j ? 1 : 0);
const m = gridOf(3, 3, (i, j) => (i * 3 + j).toFloat());
export const main: Main = print(
  xs.sum(), xs.zipWith(xs, (x, y) => x * y).sum(), xs.mean().orElse(0), xs.maximum().orElse(0),
  xs.map((x) => x * 2).sum(), xs.zipWith(xs, (x, y) => x - y).sum(),
  range(0, n).map((i) => i * 7919 % 1000).sorted().take(3).sum(),
  range(0, n).map((i) => i % 3).zipWith(range(0, n), (x, y) => x * y).sum(),
  xs.histogram(0, 1000000, 4).len(),
  m.mul(id3).at(2, 1).orElse(0), m.mul(m).sum(), m.transposed().at(0, 2).orElse(0),
  list(3, 1, 2).sorted().fold("", (s, x) => s + x.show()),
  list(3, 1, 2).runningSum().fold("", (s, x) => s + x.show() + " "),
  list({ b: 2, a: "x" }, { b: 1, a: "y" }).sorted().fold("", (s, r) => s + r.a),
);
