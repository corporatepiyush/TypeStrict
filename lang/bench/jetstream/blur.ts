// Gaussian blur of a grey picture, one pass across and one down: flat lists read at neighbours.
const width = 400;
const height = 300;
const radius = 6;
const weights = range(0, 2 * radius + 1).map((i) => (radius + 1 - (i - radius).abs()).toFloat());
const total = weights.fold(0.0, (a, w) => a + w);
const picture = range(0, width * height).map((i) => ((i * 7919 + i / 400 * 31) % 256).toFloat());
const inside = (n: Int, limit: Int): Int => n.max(0).min(limit - 1);
const across = (p: List<number>): List<number> => range(0, width * height).map((at) =>
  range(0, 2 * radius + 1).fold(0.0, (sum, k) =>
    sum + weights.at(k) * p.at(at / 400 * width + inside(at % 400 + k - radius, width))) / total);
const down = (p: List<number>): List<number> => range(0, width * height).map((at) =>
  range(0, 2 * radius + 1).fold(0.0, (sum, k) =>
    sum + weights.at(k) * p.at(inside(at / 400 + k - radius, height) * width + at % 400)) / total);
const passes = (p: List<number>, n: Int): List<number> => n <= 0 ? p : passes(down(across(p)), n - 1);
const out = passes(picture, 4);
export const main: Main = print(out.fold(0.0, (a, x) => a + x).toFixed(3), out.at(12345).toFixed(6));
