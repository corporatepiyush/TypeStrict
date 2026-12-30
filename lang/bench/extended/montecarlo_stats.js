// JS twin for montecarlo_stats.ts
const N = 250000;
const TWO_PI = 6.283185307179586;
const INV_2P32 = 1.0 / 4294967296.0;

function fillUniforms(buf, state) {
  let s = state >>> 0;
  for (let i = 0; i < N; i++) {
    s = (Math.imul(s, 1664525) + 1013904223) >>> 0;
    buf[i] = (s + 0.5) * INV_2P32;
  }
  return s;
}

function normCdf(x) {
  const ax = Math.abs(x) / 1.4142135623730951;
  const t = 1.0 / (1.0 + 0.3275911 * ax);
  const poly = t * (0.254829592
    + t * (-0.284496736
    + t * (1.421413741
    + t * (-1.453152027 + t * 1.061405429))));
  const erfcApprox = poly * Math.exp(-ax * ax);
  return x >= 0.0 ? 1.0 - 0.5 * erfcApprox : 0.5 * erfcApprox;
}

const u1 = new Float64Array(N);
const u2 = new Float64Array(N);
const u3 = new Float64Array(N);
const zCos = new Float64Array(N);
const zSin = new Float64Array(N);
const weights = new Float64Array(N);
let wSum = 0.0;
for (let i = 0; i < N; i++) {
  const w = 1.0 / (1.0 + (i % 16));
  weights[i] = w;
  wSum += w;
}

let state = 123456789 >>> 0;
const batches = 3;
let mcCallSum = 0.0, bsCallSum = 0.0, mcPutSum = 0.0, bsPutSum = 0.0;
let int3dSum = 0.0, meanSum = 0.0, varSum = 0.0, skewSum = 0.0, kurtSum = 0.0;
let minVal = 0.0, maxVal = 0.0, wMeanSum = 0.0, cumMidSum = 0.0, cumEndSum = 0.0;
let medianSum = 0.0, q95Sum = 0.0;
const histCounts = new Int32Array(16);

for (let batch = 0; batch < batches; batch++) {
  state = fillUniforms(u1, state);
  state = fillUniforms(u2, state);
  state = fillUniforms(u3, state);

  const s0 = 100.0;
  const strike = 100.0 + 5.0 * batch;
  const rate = 0.05;
  const sigma = 0.18 + 0.03 * batch;
  const maturity = 1.0;
  const drift = (rate - 0.5 * sigma * sigma) * maturity;
  const volT = sigma * Math.sqrt(maturity);
  const disc = Math.exp(-rate * maturity);

  let callSum1 = 0.0, callSum2 = 0.0, putSum1 = 0.0, putSum2 = 0.0;
  let int3d = 0.0, zSum = 0.0, zMin = Infinity, zMax = -Infinity, wzSum = 0.0;
  let cumMid = 0.0;

  for (let i = 0; i < N; i++) {
    const a = u1[i], b = u2[i], c = u3[i];
    const r = Math.sqrt(-2.0 * Math.log(a));
    const theta = TWO_PI * b;
    const zc = r * Math.cos(theta);
    const zs = r * Math.sin(theta);
    zCos[i] = zc;
    zSin[i] = zs;

    const st1 = s0 * Math.exp(drift + volT * zc);
    const st2 = s0 * Math.exp(drift + volT * zs);
    if (st1 > strike) callSum1 += st1 - strike; else putSum1 += strike - st1;
    if (st2 > strike) callSum2 += st2 - strike; else putSum2 += strike - st2;

    int3d += Math.sin(a) * Math.exp(-b * b) * Math.cos(c);

    zSum += zc;
    if (i === 125000) cumMid = zSum;
    if (zc < zMin) zMin = zc;
    if (zc > zMax) zMax = zc;
    wzSum += zc * weights[i];

    if (zc >= -4.0 && zc < 4.0) {
      let bin = Math.trunc((zc - (-4.0)) / 0.5);
      if (bin >= 16) bin = 15;
      histCounts[bin]++;
    }
  }

  const mcCall = 0.5 * (callSum1 / N + callSum2 / N) * disc;
  const mcPut = 0.5 * (putSum1 / N + putSum2 / N) * disc;
  const d1 = (Math.log(s0 / strike) + (rate + 0.5 * sigma * sigma) * maturity) / volT;
  const d2 = d1 - volT;
  const bsCall = s0 * normCdf(d1) - strike * disc * normCdf(d2);
  const bsPut = strike * disc * normCdf(-d2) - s0 * normCdf(-d1);

  const mu = zSum / N;
  let s2 = 0.0, s3 = 0.0, s4 = 0.0;
  for (let i = 0; i < N; i++) {
    const d = zCos[i] - mu;
    const d2v = d * d;
    s2 += d2v;
    s3 += d2v * d;
    s4 += d2v * d2v;
  }
  const variance = s2 / N;
  const sd = Math.sqrt(variance);
  const skewness = (s3 / N) / (sd * sd * sd);
  const kurtosis = (s4 / N) / (variance * variance);

  const ord = Float64Array.from(zCos).sort();
  const median = 0.5 * (ord[124999] + ord[125000]);
  const q95 = ord[237500];

  mcCallSum += mcCall;
  bsCallSum += bsCall;
  mcPutSum += mcPut;
  bsPutSum += bsPut;
  int3dSum += int3d / N;
  meanSum += mu;
  varSum += variance;
  skewSum += skewness;
  kurtSum += kurtosis;
  minVal = batch === 0 ? zMin : Math.min(minVal, zMin);
  maxVal = batch === 0 ? zMax : Math.max(maxVal, zMax);
  wMeanSum += wzSum / wSum;
  cumMidSum += cumMid;
  cumEndSum += zSum;
  medianSum += median;
  q95Sum += q95;
}

let histSum = 0;
const histParts = [];
for (let i = 0; i < 16; i++) {
  histSum += histCounts[i];
  histParts.push(String(histCounts[i]));
}

console.log(
  `mc_call=${(mcCallSum / batches).toFixed(6)} bs_call=${(bsCallSum / batches).toFixed(6)} mc_put=${(mcPutSum / batches).toFixed(6)} bs_put=${(bsPutSum / batches).toFixed(6)} int3d=${(int3dSum / batches).toFixed(6)} mean=${(meanSum / batches).toFixed(6)} var=${(varSum / batches).toFixed(6)} skew=${(skewSum / batches).toFixed(6)} kurt=${(kurtSum / batches).toFixed(6)} min=${minVal.toFixed(6)} max=${maxVal.toFixed(6)} wmean=${(wMeanSum / batches).toFixed(6)} cum_mid=${cumMidSum.toFixed(6)} cum_end=${cumEndSum.toFixed(6)} median=${(medianSum / batches).toFixed(6)} q95=${(q95Sum / batches).toFixed(6)} hsum=${histSum} hist=${histParts.join(",")}`,
);
