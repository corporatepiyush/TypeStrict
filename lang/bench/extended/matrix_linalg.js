// JS twin for matrix_linalg.ts
const luSize = 96;
const gridSize = 128;

function buildLuMatrix(round) {
  const m = new Float64Array(luSize * luSize);
  for (let i = 0; i < luSize; i++) {
    const shiftCol = (i + 7) % luSize;
    const rowOff = i * luSize;
    for (let j = 0; j < luSize; j++) {
      const dist = Math.abs(i - j);
      const base = 0.35 * Math.sin(0.23 * (i + 1) - 0.17 * (j + 1) + 0.11 * round) / (1.0 + 0.25 * dist);
      m[rowOff + j] = j === shiftCol ? base + 8.0 + 0.25 * Math.cos(0.19 * i + 0.31 * round) : base;
    }
  }
  return m;
}

function buildLuRhs(round) {
  const b = new Float64Array(luSize);
  for (let i = 0; i < luSize; i++) {
    b[i] = Math.sin(0.37 * (i + 1) + 0.19 * round) + 0.5 * Math.cos(0.13 * (i + 1));
  }
  return b;
}

function luSolve(aOrig, b) {
  const lu = Float64Array.from(aOrig);
  const piv = new Int32Array(luSize);
  for (let i = 0; i < luSize; i++) piv[i] = i;

  for (let k = 0; k < luSize; k++) {
    let p = k;
    let best = Math.abs(lu[k * luSize + k]);
    for (let r = k + 1; r < luSize; r++) {
      const v = Math.abs(lu[r * luSize + k]);
      if (v > best) {
        best = v;
        p = r;
      }
    }
    if (p !== k) {
      const kOff = k * luSize;
      const pOff = p * luSize;
      for (let j = 0; j < luSize; j++) {
        const tmp = lu[kOff + j];
        lu[kOff + j] = lu[pOff + j];
        lu[pOff + j] = tmp;
      }
      const tp = piv[k];
      piv[k] = piv[p];
      piv[p] = tp;
    }
    const pivOff = k * luSize;
    const diag = lu[pivOff + k];
    for (let i = k + 1; i < luSize; i++) {
      const rowOff = i * luSize;
      const factor = lu[rowOff + k] / diag;
      lu[rowOff + k] = factor;
      for (let j = k + 1; j < luSize; j++) {
        lu[rowOff + j] -= factor * lu[pivOff + j];
      }
    }
  }

  const y = new Float64Array(luSize);
  for (let i = 0; i < luSize; i++) {
    let s = b[piv[i]];
    const rowOff = i * luSize;
    for (let j = 0; j < i; j++) s -= lu[rowOff + j] * y[j];
    y[i] = s;
  }

  const x = new Float64Array(luSize);
  for (let i = luSize - 1; i >= 0; i--) {
    let s = y[i];
    const rowOff = i * luSize;
    for (let j = i + 1; j < luSize; j++) s -= lu[rowOff + j] * x[j];
    x[i] = s / lu[rowOff + i];
  }
  return x;
}

function matVec(a, x, n) {
  const out = new Float64Array(n);
  for (let i = 0; i < n; i++) {
    let acc = 0.0;
    const rowOff = i * n;
    for (let j = 0; j < n; j++) acc += a[rowOff + j] * x[j];
    out[i] = acc;
  }
  return out;
}

function powerIter(cells, v0, iters) {
  let v = v0;
  let rq = 0.0;
  for (let it = iters; it >= 1; it--) {
    const cv = matVec(cells, v, gridSize);
    let num = 0.0;
    let den = 0.0;
    let cnorm2 = 0.0;
    for (let i = 0; i < gridSize; i++) {
      num += v[i] * cv[i];
      den += v[i] * v[i];
      cnorm2 += cv[i] * cv[i];
    }
    rq = num / den;
    if (it <= 1) return rq;
    const invNorm = 1.0 / Math.sqrt(cnorm2);
    for (let i = 0; i < gridSize; i++) cv[i] *= invNorm;
    v = cv;
  }
  return rq;
}

let xSum = 0.0, xMean = 0.0, xMin = 0.0, xMax = 0.0, maxRes = 0.0;
for (let round = 0; round < 48; round++) {
  const aOrig = buildLuMatrix(round);
  const b = buildLuRhs(round);
  const x = luSolve(aOrig, b);
  const ax = matVec(aOrig, x, luSize);
  let res2 = 0.0, sx = 0.0, mn = x[0], mx = x[0];
  for (let i = 0; i < luSize; i++) {
    const d = ax[i] - b[i];
    res2 += d * d;
    sx += x[i];
    if (x[i] < mn) mn = x[i];
    if (x[i] > mx) mx = x[i];
  }
  const res = Math.sqrt(res2);
  xSum += sx;
  xMean += sx / luSize;
  xMin = round === 0 ? mn : Math.min(xMin, mn);
  xMax = round === 0 ? mx : Math.max(xMax, mx);
  if (res > maxRes) maxRes = res;
}

let traceSum = 0.0, eigSum = 0.0, checkSum = 0.0, cellMean = 0.0, cellMin = 0.0, cellMax = 0.0;
const aMat = new Float64Array(gridSize * gridSize);
const bMat = new Float64Array(gridSize * gridSize);
const cMat = new Float64Array(gridSize * gridSize);
const invSqrtN = 1.0 / Math.sqrt(gridSize);

for (let round = 0; round < 36; round++) {
  for (let i = 0; i < gridSize; i++) {
    const rowOff = i * gridSize;
    for (let j = 0; j < gridSize; j++) {
      const diagA = i === j ? 0.8 : 0.0;
      const diagB = i === j ? 0.6 : 0.0;
      aMat[rowOff + j] = 0.015 * (1.0 + 0.5 * Math.sin(0.11 * (i + 1) + 0.07 * (j + 1) + 0.13 * round) + diagA);
      bMat[rowOff + j] = 0.015 * (1.0 + 0.5 * Math.cos(0.09 * (i + 1) - 0.13 * (j + 1) + 0.17 * round) + diagB);
    }
  }
  cMat.fill(0.0);
  for (let i = 0; i < gridSize; i++) {
    const iOff = i * gridSize;
    for (let k = 0; k < gridSize; k++) {
      const aik = aMat[iOff + k];
      const kOff = k * gridSize;
      for (let j = 0; j < gridSize; j++) {
        cMat[iOff + j] += aik * bMat[kOff + j];
      }
    }
  }
  for (let i = 0; i < gridSize; i++) {
    const iOff = i * gridSize;
    for (let j = 0; j < gridSize; j++) {
      cMat[iOff + j] += aMat[j * gridSize + i];
    }
  }
  let trace = 0.0;
  for (let i = 0; i < gridSize; i++) trace += cMat[i * gridSize + i];
  let gSum = 0.0, cMin = cMat[0], cMax = cMat[0];
  for (let idx = 0; idx < gridSize * gridSize; idx++) {
    const val = cMat[idx];
    gSum += val;
    if (val < cMin) cMin = val;
    if (val > cMax) cMax = val;
  }
  const v0 = new Float64Array(gridSize);
  for (let i = 0; i < gridSize; i++) v0[i] = invSqrtN + 0.001 * (i % 7);
  const eig = powerIter(cMat, v0, 20);
  traceSum += trace;
  eigSum += eig;
  checkSum += gSum;
  cellMean += gSum / (gridSize * gridSize);
  cellMin = round === 0 ? cMin : Math.min(cellMin, cMin);
  cellMax = round === 0 ? cMax : Math.max(cellMax, cMax);
}

console.log(
  `lu_res=${maxRes.toFixed(6)}`,
  `lu_xsum=${xSum.toFixed(6)}`,
  `lu_xmean=${xMean.toFixed(6)}`,
  `lu_xmin=${xMin.toFixed(6)}`,
  `lu_xmax=${xMax.toFixed(6)}`,
  `grid_trace=${traceSum.toFixed(6)}`,
  `grid_eig=${eigSum.toFixed(6)}`,
  `grid_sum=${checkSum.toFixed(6)}`,
  `grid_mean=${cellMean.toFixed(6)}`,
  `grid_min=${cellMin.toFixed(6)}`,
  `grid_max=${cellMax.toFixed(6)}`,
);
