// 3D Mesh Sine-Wave Vertex Morphing (JetStream 3 / bomb-subtests 3d-morph) — Node.js twin.
"use strict";

const loops = 15;
const nx = 120;
const nz = 120;
const PI = 3.141592653589793;
const pi2nx = PI * 8.0 / 120.0;

function morph(a, f) {
  const f30 = -(50.0 * Math.sin(f * PI * 2.0));
  const negF30 = -f30;
  for (let i = 0; i < nz; i++) {
    for (let j = 0; j < nx; j++) {
      a[3 * (i * nx + j) + 1] = Math.sin((j - 1) * pi2nx) * negF30;
    }
  }
}

let passed = 0;
let absTotal = 0.0;
let sample = 0.0;
for (let r = 0; r < 40; r++) {
  const a = new Float64Array(nx * nz * 3);
  for (let step = 0; step < loops; step++) {
    morph(a, step / loops);
  }
  let diagSum = 0.0;
  let absSum = 0.0;
  for (let i = 0; i < nx; i++) {
    const v = a[3 * (i * nx + i) + 1];
    diagSum += v;
    absSum += Math.abs(v);
  }
  if (Math.abs(diagSum) < 1e-13) passed++;
  absTotal += absSum;
  sample = a[3 * (5 * nx + 7) + 1];
}
console.log(`${passed} ${absTotal.toFixed(6)} ${sample.toFixed(6)}`);
