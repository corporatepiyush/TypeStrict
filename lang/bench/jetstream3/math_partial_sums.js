"use strict";
const twoThirds = 2.0 / 3.0;

function partial(n) {
  let a1 = 0.0, a2 = 0.0, a3 = 0.0, a4 = 0.0, a5 = 0.0;
  let a6 = 0.0, a7 = 0.0, a8 = 0.0, a9 = 0.0;
  let alt = -1.0;
  for (let k = 1; k <= n; k++) {
    const k2 = k * k;
    const k3 = k2 * k;
    const sk = Math.sin(k);
    const ck = Math.cos(k);
    alt = -alt;

    a1 += Math.pow(twoThirds, k - 1);
    a2 += Math.pow(k, -0.5);
    a3 += 1.0 / (k * (k + 1.0));
    a4 += 1.0 / (k3 * sk * sk);
    a5 += 1.0 / (k3 * ck * ck);
    a6 += 1.0 / k;
    a7 += 1.0 / k2;
    a8 += alt / k;
    a9 += alt / (2.0 * k - 1.0);
  }
  return { a1, a2, a3, a4, a5, a6, a7, a8, a9 };
}

const s = { a1: 0, a2: 0, a3: 0, a4: 0, a5: 0, a6: 0, a7: 0, a8: 0, a9: 0 };
for (let r = 0; r < 30; r++) {
  for (let i = 1024; i <= 16384; i *= 2) {
    const p = partial(i);
    s.a1 += p.a1; s.a2 += p.a2; s.a3 += p.a3; s.a4 += p.a4; s.a5 += p.a5;
    s.a6 += p.a6; s.a7 += p.a7; s.a8 += p.a8; s.a9 += p.a9;
  }
}
const classic = s.a6 + s.a7 + s.a8 + s.a9;
const trig = s.a1 + s.a2 + s.a3 + s.a4 + s.a5;
console.log(
  `${classic.toFixed(6)} ${trig.toFixed(6)} ${s.a1.toFixed(6)} ${s.a2.toFixed(6)} ${s.a3.toFixed(6)} ${s.a4.toFixed(6)} ${s.a5.toFixed(6)} ${s.a6.toFixed(6)} ${s.a7.toFixed(6)} ${s.a8.toFixed(6)} ${s.a9.toFixed(6)}`
);
