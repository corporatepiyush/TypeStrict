const size = 9;
const p = [...Array(size).keys()];
const count = [...Array(size).keys()];
let r = size, most = 0, sum = 0, turn = 0;
for (;;) {
  for (; r !== 1; r--) count[r - 1] = r;
  const q = p.slice();
  let n = 0;
  for (let first = q[0]; first !== 0; first = q[0]) {
    for (let i = 0, j = first; i < j; i++, j--) [q[i], q[j]] = [q[j], q[i]];
    n++;
  }
  most = Math.max(most, n);
  sum += turn % 2 === 0 ? n : -n;
  turn++;
  for (r = 1; ; r++) {
    if (r === size) { console.log(sum + " " + most); process.exit(0); }
    const first = p[0];
    for (let i = 0; i < r; i++) p[i] = p[i + 1];
    p[r] = first;
    if (--count[r] > 0) break;
  }
}
