const width = 400, height = 300, radius = 6;
const weights = [];
for (let i = 0; i <= 2 * radius; i++) weights.push(radius + 1 - Math.abs(i - radius));
const total = weights.reduce((a, b) => a + b, 0);
let p = new Float64Array(width * height);
for (let i = 0; i < p.length; i++) p[i] = (i * 7919 + (i / 400 | 0) * 31) % 256;
const inside = (n, limit) => Math.min(Math.max(n, 0), limit - 1);
const pass = (from, down) => {
  const out = new Float64Array(width * height);
  for (let at = 0; at < out.length; at++) {
    const row = at / 400 | 0, column = at % 400;
    let sum = 0;
    for (let k = 0; k <= 2 * radius; k++)
      sum += weights[k] * from[down ? inside(row + k - radius, height) * width + column : row * width + inside(column + k - radius, width)];
    out[at] = sum / total;
  }
  return out;
};
for (let n = 0; n < 4; n++) p = pass(pass(p, false), true);
let sum = 0;
for (const x of p) sum += x;
console.log(sum.toFixed(3) + " " + p[12345].toFixed(6));
