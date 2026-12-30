// Dense Linear Algebra & Systems of Equations:
// - Idris-style shape-indexed Grid<128, 128> (gridOf, mul, plus, transposed, sum, cells, at)
// - List<number> compute kernels (sum, zipWith, mean, minimum, maximum)
// - Dense 96x96 LU Decomposition with Partial Pivoting + forward/back substitution solving Ax = b
// - Perron-Frobenius power iteration for dominant eigenvalue

const luSize: Positive = 96;
const gridSize: Positive = 128;

// Build a well-conditioned 96x96 non-symmetric matrix with shifted strong entries so partial
// pivoting genuinely swaps rows across every column while keeping condition number low.
const buildLuMatrix = (round: Int): List<number> => {
  const rf = round.toFloat();
  return generate(9216, (idx) => {
    const i = idx / luSize;
    const j = idx % luSize;
    const shiftCol = (i + 7) % luSize;
    const dist = (i - j).abs().toFloat();
    const base = 0.35 * ((0.23 * (i + 1).toFloat() - 0.17 * (j + 1).toFloat() + 0.11 * rf).sin()) / (1.0 + 0.25 * dist);
    return j === shiftCol ? base + 8.0 + 0.25 * (0.19 * i.toFloat() + 0.31 * rf).cos() : base;
  });
};

const buildLuRhs = (round: Int): List<number> => {
  const rf = round.toFloat();
  return range(0, luSize).map((i) =>
    (0.37 * (i + 1).toFloat() + 0.19 * rf).sin() + 0.5 * (0.13 * (i + 1).toFloat()).cos(),
  );
};

// Find row p in [k, n) with largest |m[p*n + k]|
const findPivot = (m: List<number>, k: Int, r: Int, bestRow: Int, bestVal: number): Int =>
  match(r >= luSize)
    .case(true, () => bestRow)
    .case(false, () => {
      const v = m.at(r * luSize + k).abs();
      return v > bestVal
        ? findPivot(m, k, r + 1, r, v)
        : findPivot(m, k, r + 1, bestRow, bestVal);
    })
    .end();

const swapRow = (m: List<number>, r1: Int, r2: Int, j: Int): List<number> =>
  match(j >= luSize)
    .case(true, () => m)
    .case(false, () => {
      const i1 = r1 * luSize + j;
      const i2 = r2 * luSize + j;
      const v1 = m.at(i1);
      const v2 = m.at(i2);
      return swapRow(m.set(i1, v2).set(i2, v1), r1, r2, j + 1);
    })
    .end();

const elimCols = (m: List<number>, rowOff: Int, pivOff: Int, factor: number, j: Int): List<number> =>
  match(j >= luSize)
    .case(true, () => m)
    .case(false, () => {
      const idx = rowOff + j;
      const next = m.at(idx) - factor * m.at(pivOff + j);
      return elimCols(m.set(idx, next), rowOff, pivOff, factor, j + 1);
    })
    .end();

const elimRows = (m: List<number>, k: Int, pivDiag: number, i: Int): List<number> =>
  match(i >= luSize)
    .case(true, () => m)
    .case(false, () => {
      const rowOff = i * luSize;
      const factor = m.at(rowOff + k) / pivDiag;
      const m1 = m.set(rowOff + k, factor);
      return elimRows(elimCols(m1, rowOff, k * luSize, factor, k + 1), k, pivDiag, i + 1);
    })
    .end();

type LuFactor = { readonly lu: List<number>; readonly piv: List<Int> };

const factorLoop = (m: List<number>, piv: List<Int>, k: Int): LuFactor =>
  match(k >= luSize)
    .case(true, () => ({ lu: m, piv }))
    .case(false, () => {
      const p = findPivot(m, k, k + 1, k, m.at(k * luSize + k).abs());
      const mSwapped = p === k ? m : swapRow(m, k, p, 0);
      const pivSwapped = p === k ? piv : piv.swap(k, p);
      const diag = mSwapped.at(k * luSize + k);
      const mElim = elimRows(mSwapped, k, diag, k + 1);
      return factorLoop(mElim, pivSwapped, k + 1);
    })
    .end();

const fwdDot = (lu: List<number>, y: List<number>, rowOff: Int, j: Int, i: Int, acc: number): number =>
  j >= i ? acc : fwdDot(lu, y, rowOff, j + 1, i, acc + lu.at(rowOff + j) * y.at(j));

const forwardSub = (lu: List<number>, piv: List<Int>, b: List<number>, y: List<number>, i: Int): List<number> =>
  match(i >= luSize)
    .case(true, () => y)
    .case(false, () => {
      const s = b.at(piv.at(i)) - fwdDot(lu, y, i * luSize, 0, i, 0.0);
      return forwardSub(lu, piv, b, y.set(i, s), i + 1);
    })
    .end();

const backDot = (lu: List<number>, x: List<number>, rowOff: Int, j: Int, acc: number): number =>
  j >= luSize ? acc : backDot(lu, x, rowOff, j + 1, acc + lu.at(rowOff + j) * x.at(j));

const backSub = (lu: List<number>, y: List<number>, x: List<number>, i: Int): List<number> =>
  match(i < 0)
    .case(true, () => x)
    .case(false, () => {
      const rowOff = i * luSize;
      const s = (y.at(i) - backDot(lu, x, rowOff, i + 1, 0.0)) / lu.at(rowOff + i);
      return backSub(lu, y, x.set(i, s), i - 1);
    })
    .end();

const matVecRow = (a: List<number>, x: List<number>, rowOff: Int, j: Int, n: Int, acc: number): number =>
  j >= n ? acc : matVecRow(a, x, rowOff, j + 1, n, acc + a.at(rowOff + j) * x.at(j));

const matVec = (a: List<number>, x: List<number>, n: Int): List<number> =>
  range(0, n).map((i) => matVecRow(a, x, i * n, 0, n, 0.0));

// Power iteration for dominant eigenvalue of positive matrix C (128x128) using List<number> kernels
const powerIter = (cells: List<number>, v: List<number>, iters: Int): number => {
  const cv = matVec(cells, v, gridSize);
  const rq = v.zipWith(cv, (a, b) => a * b).sum() / v.zipWith(v, (a, b) => a * b).sum();
  return match(iters <= 1)
    .case(true, () => rq)
    .case(false, () => {
      const norm = cv.zipWith(cv, (a, b) => a * b).sum().sqrt();
      const invNorm = 1.0 / norm;
      return powerIter(cells, cv.map((val) => val * invNorm), iters - 1);
    })
    .end();
};

type LuSummary = {
  readonly xSum: number;
  readonly xMean: number;
  readonly xMin: number;
  readonly xMax: number;
  readonly maxRes: number;
};

const runLuRounds = (round: Int, total: Int, acc: LuSummary): LuSummary =>
  match(round >= total)
    .case(true, () => acc)
    .case(false, () => {
      const aOrig = buildLuMatrix(round);
      const b = buildLuRhs(round);
      const aWork = aOrig.map((v) => v);
      const initPiv = range(0, luSize);
      const fac = factorLoop(aWork, initPiv, 0);
      const y = forwardSub(fac.lu, fac.piv, b, filled(96, 0.0), 0);
      const x = backSub(fac.lu, y, filled(96, 0.0), luSize - 1);
      const ax = matVec(aOrig, x, luSize);
      const diff = ax.zipWith(b, (ai, bi) => ai - bi);
      const res = diff.zipWith(diff, (d1, d2) => d1 * d2).sum().sqrt();
      return runLuRounds(round + 1, total, {
        xSum: acc.xSum + x.sum(),
        xMean: acc.xMean + x.mean().orElse(0.0),
        xMin: round === 0 ? x.minimum().orElse(0.0) : acc.xMin.min(x.minimum().orElse(0.0)),
        xMax: round === 0 ? x.maximum().orElse(0.0) : acc.xMax.max(x.maximum().orElse(0.0)),
        maxRes: acc.maxRes.max(res),
      });
    })
    .end();

type GridSummary = {
  readonly traceSum: number;
  readonly eigSum: number;
  readonly checkSum: number;
  readonly cellMean: number;
  readonly cellMin: number;
  readonly cellMax: number;
};

const runGridRounds = (round: Int, total: Int, acc: GridSummary): GridSummary =>
  match(round >= total)
    .case(true, () => acc)
    .case(false, () => {
      const rf = round.toFloat();
      const a: Grid<128, 128> = gridOf(128, 128, (i, j) => {
        const diag = i === j ? 0.8 : 0.0;
        return 0.015 * (1.0 + 0.5 * (0.11 * (i + 1).toFloat() + 0.07 * (j + 1).toFloat() + 0.13 * rf).sin() + diag);
      });
      const b: Grid<128, 128> = gridOf(128, 128, (i, j) => {
        const diag = i === j ? 0.6 : 0.0;
        return 0.015 * (1.0 + 0.5 * (0.09 * (i + 1).toFloat() - 0.13 * (j + 1).toFloat() + 0.17 * rf).cos() + diag);
      });
      // C = A * B + A^T (shape-indexed Grid<128, 128>)
      const c: Grid<128, 128> = a.mul(b).plus(a.transposed());
      const trace = range(0, gridSize).map((i) => c.at(i, i).orElse(0.0)).sum();
      const cells = c.cells();
      const gSum = c.sum();
      const cMean = cells.mean().orElse(0.0);
      const cMin = cells.minimum().orElse(0.0);
      const cMax = cells.maximum().orElse(0.0);
      const v0 = range(0, gridSize).map((i) => 1.0 / (gridSize.toFloat().sqrt()) + 0.001 * (i % 7).toFloat());
      const eig = powerIter(cells, v0, 20);
      return runGridRounds(round + 1, total, {
        traceSum: acc.traceSum + trace,
        eigSum: acc.eigSum + eig,
        checkSum: acc.checkSum + gSum,
        cellMean: acc.cellMean + cMean,
        cellMin: round === 0 ? cMin : acc.cellMin.min(cMin),
        cellMax: round === 0 ? cMax : acc.cellMax.max(cMax),
      });
    })
    .end();

const lu = runLuRounds(0, 48, { xSum: 0.0, xMean: 0.0, xMin: 0.0, xMax: 0.0, maxRes: 0.0 });
const gr = runGridRounds(0, 36, { traceSum: 0.0, eigSum: 0.0, checkSum: 0.0, cellMean: 0.0, cellMin: 0.0, cellMax: 0.0 });

export const main: Main = print(
  `lu_res=${lu.maxRes.toFixed(6)}`,
  `lu_xsum=${lu.xSum.toFixed(6)}`,
  `lu_xmean=${lu.xMean.toFixed(6)}`,
  `lu_xmin=${lu.xMin.toFixed(6)}`,
  `lu_xmax=${lu.xMax.toFixed(6)}`,
  `grid_trace=${gr.traceSum.toFixed(6)}`,
  `grid_eig=${gr.eigSum.toFixed(6)}`,
  `grid_sum=${gr.checkSum.toFixed(6)}`,
  `grid_mean=${gr.cellMean.toFixed(6)}`,
  `grid_min=${gr.cellMin.toFixed(6)}`,
  `grid_max=${gr.cellMax.toFixed(6)}`,
);
