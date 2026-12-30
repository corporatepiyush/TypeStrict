const size = 400;
const entry = (i, j) => 1 / (((i + j) * (i + j + 1) / 2 | 0) + i + 1);
const times = (v, flip) => {
  const out = new Float64Array(size);
  for (let i = 0; i < size; i++) {
    let sum = 0;
    for (let j = 0; j < size; j++) sum += (flip ? entry(j, i) : entry(i, j)) * v[j];
    out[i] = sum;
  }
  return out;
};
const both = (v) => times(times(v, false), true);
let u = new Float64Array(size).fill(1), v;
for (let k = 10; ; k--) {
  v = both(u);
  if (k <= 1) break;
  u = both(v);
}
const dot = (a, b) => { let s = 0; for (let i = 0; i < size; i++) s += a[i] * b[i]; return s; };
console.log(Math.sqrt(dot(u, v) / dot(v, v)).toFixed(9));
