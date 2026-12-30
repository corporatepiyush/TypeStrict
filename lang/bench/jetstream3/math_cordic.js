"use strict";
const agConst = 0.6072529350;
const fixed = (x) => x * 65536.0;
const toFloat = (x) => x / 65536.0;

const angles = [
  fixed(45.0), fixed(26.565), fixed(14.0362), fixed(7.12502),
  fixed(3.57633), fixed(1.78991), fixed(0.895174), fixed(0.447614),
  fixed(0.223811), fixed(0.111906), fixed(0.055953), fixed(0.027977),
];

function cordicsincos(target) {
  let x = fixed(agConst);
  let y = 0.0;
  const targetAngle = fixed(target);
  let currAngle = 0.0;
  for (let step = 0; step < 12; step++) {
    if (targetAngle > currAngle) {
      const newX = x - (y >> step);
      y = (x >> step) + y;
      x = newX;
      currAngle += angles[step];
    } else {
      const newX = x + (y >> step);
      y = -(x >> step) + y;
      x = newX;
      currAngle -= angles[step];
    }
  }
  return toFloat(x) * toFloat(y);
}

function runBatch(runs, target) {
  let total = 0.0;
  for (let i = 0; i < runs; i++) {
    total += cordicsincos(target);
  }
  return total;
}

const single = runBatch(25000, 28.027);
let total = 0.0;
for (let r = 0; r < 80; r++) {
  total += runBatch(25000, 28.027);
}
console.log(`${single.toFixed(9)} ${total.toFixed(6)}`);
