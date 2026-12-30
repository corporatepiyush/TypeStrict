// JS twin for fft_convolve.ts
const N = 8192;
const LOG_N = 13;
const TWO_PI = 6.283185307179586;
const FIR_TAPS = 32;

const bitRev = new Int32Array(N);
for (let i = 0; i < N; i++) {
  let x = i, acc = 0;
  for (let b = 0; b < LOG_N; b++) {
    acc = (acc << 1) | (x & 1);
    x >>= 1;
  }
  bitRev[i] = acc;
}

function fftInPlace(re, im, invert) {
  for (let i = 0; i < N; i++) {
    const j = bitRev[i];
    if (i < j) {
      let tmp = re[i]; re[i] = re[j]; re[j] = tmp;
      tmp = im[i]; im[i] = im[j]; im[j] = tmp;
    }
  }
  const sign = invert ? 1.0 : -1.0;
  for (let half = 1; half < N; half <<= 1) {
    const step = half << 1;
    const ang = sign * TWO_PI / step;
    for (let j = 0; j < half; j++) {
      const theta = ang * j;
      const wRe = Math.cos(theta);
      const wIm = Math.sin(theta);
      for (let base = 0; base < N; base += step) {
        const uIdx = base + j;
        const vIdx = uIdx + half;
        const uRe = re[uIdx], uIm = im[uIdx];
        const vRe = re[vIdx], vIm = im[vIdx];
        const tRe = vRe * wRe - vIm * wIm;
        const tIm = vRe * wIm + vIm * wRe;
        re[uIdx] = uRe + tRe;
        im[uIdx] = uIm + tIm;
        re[vIdx] = uRe - tRe;
        im[vIdx] = uIm - tIm;
      }
    }
  }
  if (invert) {
    const invN = 1.0 / N;
    for (let i = 0; i < N; i++) {
      re[i] *= invN;
      im[i] *= invN;
    }
  }
}

let peakSum = 0.0, timeEnergySum = 0.0, freqEnergySum = 0.0;
let parsevalMaxErr = 0.0, roundtripMaxErr = 0.0, convMaxErr = 0.0;
let convEnergySum = 0.0, autoCorrLag0Sum = 0.0;

const sig = new Float64Array(N);
const ker = new Float64Array(N);
const specRe = new Float64Array(N);
const specIm = new Float64Array(N);
const backRe = new Float64Array(N);
const backIm = new Float64Array(N);
const powerSpec = new Float64Array(N);
const acRe = new Float64Array(N);
const acIm = new Float64Array(N);
const kerRe = new Float64Array(N);
const kerIm = new Float64Array(N);
const prodRe = new Float64Array(N);
const prodIm = new Float64Array(N);
const invN = 1.0 / N;

for (let round = 0; round < 8; round++) {
  const f1 = 5 + round * 7;
  const f2 = 31 + round * 11;
  const f3 = 127 + round * 19;
  const f4 = 509 + round * 23;
  for (let k = 0; k < N; k++) {
    const t = TWO_PI * k * invN;
    sig[k] = Math.sin(f1 * t)
      + 0.6 * Math.cos(f2 * t + 0.3 * round)
      + 0.35 * Math.sin(f3 * t - 0.2 * round)
      + 0.15 * Math.cos(f4 * t + 0.1 * round);
  }

  specRe.set(sig);
  specIm.fill(0.0);
  fftInPlace(specRe, specIm, false);

  let peak = 0.0, timeEnergy = 0.0, powerSum = 0.0;
  for (let k = 0; k < N; k++) {
    const p = specRe[k] * specRe[k] + specIm[k] * specIm[k];
    powerSpec[k] = p;
    powerSum += p;
    const mag = Math.sqrt(p);
    if (mag > peak) peak = mag;
    timeEnergy += sig[k] * sig[k];
  }
  const freqEnergy = powerSum * invN;
  const parsevalErr = Math.abs(timeEnergy - freqEnergy);
  if (parsevalErr > parsevalMaxErr) parsevalMaxErr = parsevalErr;

  backRe.set(specRe);
  backIm.set(specIm);
  fftInPlace(backRe, backIm, true);
  let rtErr = 0.0;
  for (let k = 0; k < N; k++) {
    const d = Math.abs(sig[k] - backRe[k]);
    if (d > rtErr) rtErr = d;
  }
  if (rtErr > roundtripMaxErr) roundtripMaxErr = rtErr;

  acRe.set(powerSpec);
  acIm.fill(0.0);
  fftInPlace(acRe, acIm, true);
  autoCorrLag0Sum += acRe[0];

  for (let ch = 0; ch < 7; ch++) {
    ker.fill(0.0);
    for (let k = 0; k < FIR_TAPS; k++) {
      ker[k] = (1.0 / (k + 1)) * Math.cos((0.2 + 0.07 * ch) * k + 0.1 * round);
    }
    kerRe.set(ker);
    kerIm.fill(0.0);
    fftInPlace(kerRe, kerIm, false);
    for (let k = 0; k < N; k++) {
      prodRe[k] = specRe[k] * kerRe[k] - specIm[k] * kerIm[k];
      prodIm[k] = specRe[k] * kerIm[k] + specIm[k] * kerRe[k];
    }
    fftInPlace(prodRe, prodIm, true);
    let cErr = 0.0, cEnergy = 0.0;
    for (let idx = 0; idx < N; idx++) {
      let acc = 0.0;
      for (let m = 0; m < FIR_TAPS; m++) {
        const sIdx = idx >= m ? idx - m : idx - m + N;
        acc += ker[m] * sig[sIdx];
      }
      const d = Math.abs(prodRe[idx] - acc);
      if (d > cErr) cErr = d;
      cEnergy += prodRe[idx] * prodRe[idx];
    }
    if (cErr > convMaxErr) convMaxErr = cErr;
    convEnergySum += cEnergy;
  }

  peakSum += peak;
  timeEnergySum += timeEnergy;
  freqEnergySum += freqEnergy;
}

console.log(
  `peak=${peakSum.toFixed(6)}`,
  `timeE=${timeEnergySum.toFixed(6)}`,
  `freqE=${freqEnergySum.toFixed(6)}`,
  `parsevalErr=${parsevalMaxErr.toFixed(6)}`,
  `rtErr=${roundtripMaxErr.toFixed(6)}`,
  `convErr=${convMaxErr.toFixed(6)}`,
  `convE=${convEnergySum.toFixed(6)}`,
  `ac0=${autoCorrLag0Sum.toFixed(6)}`,
);
