// Monte Carlo Numerical Integration, Black-Scholes Option Pricing & Statistical Moments
// Exercises TypeStrict List<number> compute kernels:
// range, map, zipWith, sum, mean, minimum, maximum, runningSum, histogram, sorted
// Deterministic Box-Muller normal variates from a 32-bit LCG PRNG (N = 250,000 samples).

type U32 = Integer<"u32">;

const sampleCount = 250000;
const twoPi = 6.283185307179586;
const inv2p32 = 1.0 / 4294967296.0;

const lcgStep = (state: U32): U32 =>
  state.mulWrapping(1664525).addWrapping(1013904223);

type UniformStream = { readonly values: List<number>; readonly state: U32 };

const fillUniforms = (buf: List<number>, state: U32, i: Int, limit: Int): UniformStream =>
  match(i >= limit)
    .case(true, () => ({ values: buf, state }))
    .case(false, () => {
      const next = lcgStep(state);
      const u = (next.widen().toFloat() + 0.5) * inv2p32;
      return fillUniforms(buf.set(i, u), next, i + 1, limit);
    })
    .end();

// Standard normal CDF via Abramowitz-Stegun 7.1.26 erf approximation
const normCdf = (x: number): number => {
  const ax = x.abs() / 1.4142135623730951;
  const t = 1.0 / (1.0 + 0.3275911 * ax);
  const poly = t * (0.254829592
    + t * (-0.284496736
    + t * (1.421413741
    + t * (-1.453152027 + t * 1.061405429))));
  const erfcApprox = poly * (0.0 - ax * ax).exp();
  return x >= 0.0 ? 1.0 - 0.5 * erfcApprox : 0.5 * erfcApprox;
};

type BatchAcc = {
  readonly state: U32;
  readonly mcCallSum: number;
  readonly bsCallSum: number;
  readonly mcPutSum: number;
  readonly bsPutSum: number;
  readonly int3dSum: number;
  readonly meanSum: number;
  readonly varSum: number;
  readonly skewSum: number;
  readonly kurtSum: number;
  readonly minVal: number;
  readonly maxVal: number;
  readonly wMeanSum: number;
  readonly cumMidSum: number;
  readonly cumEndSum: number;
  readonly medianSum: number;
  readonly q95Sum: number;
  readonly histCounts: List<Int>;
};

const runBatches = (batch: Int, total: Int, acc: BatchAcc): BatchAcc =>
  match(batch >= total)
    .case(true, () => acc)
    .case(false, () => {
      const bf = batch.toFloat();
      const s1 = fillUniforms(filled(250000, 0.0), acc.state, 0, sampleCount);
      const s2 = fillUniforms(filled(250000, 0.0), s1.state, 0, sampleCount);
      const s3 = fillUniforms(filled(250000, 0.0), s2.state, 0, sampleCount);

      const u1 = s1.values;
      const u2 = s2.values;
      const u3 = s3.values;

      // Box-Muller transform via zipWith kernel (both cos and sin branches exercised)
      const zCos = u1.zipWith(u2, (a, b) => (-2.0 * a.log()).sqrt() * (twoPi * b).cos());
      const zSin = u1.zipWith(u2, (a, b) => (-2.0 * a.log()).sqrt() * (twoPi * b).sin());

      // European Call & Put Monte Carlo pricing vs closed-form Black-Scholes
      const s0 = 100.0;
      const strike = 100.0 + 5.0 * bf;
      const rate = 0.05;
      const sigma = 0.18 + 0.03 * bf;
      const maturity = 1.0;
      const drift = (rate - 0.5 * sigma * sigma) * maturity;
      const volT = sigma * maturity.sqrt();
      const disc = (0.0 - rate * maturity).exp();

      const st1 = zCos.map((z) => s0 * (drift + volT * z).exp());
      const st2 = zSin.map((z) => s0 * (drift + volT * z).exp());
      const mcCall = 0.5 * (
        st1.map((s) => (s - strike).max(0.0)).mean().orElse(0.0)
        + st2.map((s) => (s - strike).max(0.0)).mean().orElse(0.0)
      ) * disc;
      const mcPut = 0.5 * (
        st1.map((s) => (strike - s).max(0.0)).mean().orElse(0.0)
        + st2.map((s) => (strike - s).max(0.0)).mean().orElse(0.0)
      ) * disc;

      const d1 = ((s0 / strike).log() + (rate + 0.5 * sigma * sigma) * maturity) / volT;
      const d2 = d1 - volT;
      const bsCall = s0 * normCdf(d1) - strike * disc * normCdf(d2);
      const bsPut = strike * disc * normCdf(0.0 - d2) - s0 * normCdf(0.0 - d1);

      // 3D Monte Carlo integral on [0, 1]^3: integral sin(x) * exp(-y^2) * cos(z) dx dy dz
      const sinX = u1.map((x) => x.sin());
      const expY = u2.map((y) => (0.0 - y * y).exp());
      const cosZ = u3.map((z) => z.cos());
      const integral3d = sinX
        .zipWith(expY, (a, b) => a * b)
        .zipWith(cosZ, (ab, c) => ab * c)
        .mean()
        .orElse(0.0);

      // Statistical moments (mean, variance, skewness, kurtosis) via zipWith/sum/mean/min/max
      const nf = sampleCount.toFloat();
      const mu = zCos.mean().orElse(0.0);
      const devs = zCos.map((z) => z - mu);
      const d2List = devs.zipWith(devs, (a, b) => a * b);
      const variance = d2List.sum() / nf;
      const sd = variance.sqrt();
      const d3List = d2List.zipWith(devs, (a, b) => a * b);
      const skewness = (d3List.sum() / nf) / (sd * sd * sd);
      const d4List = d2List.zipWith(d2List, (a, b) => a * b);
      const kurtosis = (d4List.sum() / nf) / (variance * variance);
      const zMin = zCos.minimum().orElse(0.0);
      const zMax = zCos.maximum().orElse(0.0);

      // Weighted check exercising range(0, N).map + zipWith + sum
      const weights = range(0, sampleCount).map((i) => 1.0 / (1.0 + (i % 16).toFloat()));
      const wMean = zCos.zipWith(weights, (z, w) => z * w).sum() / weights.sum();

      // 16-bin histogram over [-4.0, 4.0)
      const hist = zCos.histogram(-4.0, 4.0, 16);
      const nextHist = acc.histCounts.zipWith(hist, (a, b) => a + b);

      // runningSum and median via sorted()
      const cum = zCos.runningSum();
      const cumMid = cum.at(125000);
      const cumLast = cum.last().orElse(0.0);
      const ord = zCos.sorted();
      const median = 0.5 * (ord.at(124999) + ord.at(125000));
      const q95 = ord.at(237500);

      return runBatches(batch + 1, total, {
        state: s3.state,
        mcCallSum: acc.mcCallSum + mcCall,
        bsCallSum: acc.bsCallSum + bsCall,
        mcPutSum: acc.mcPutSum + mcPut,
        bsPutSum: acc.bsPutSum + bsPut,
        int3dSum: acc.int3dSum + integral3d,
        meanSum: acc.meanSum + mu,
        varSum: acc.varSum + variance,
        skewSum: acc.skewSum + skewness,
        kurtSum: acc.kurtSum + kurtosis,
        minVal: batch === 0 ? zMin : acc.minVal.min(zMin),
        maxVal: batch === 0 ? zMax : acc.maxVal.max(zMax),
        wMeanSum: acc.wMeanSum + wMean,
        cumMidSum: acc.cumMidSum + cumMid,
        cumEndSum: acc.cumEndSum + cumLast,
        medianSum: acc.medianSum + median,
        q95Sum: acc.q95Sum + q95,
        histCounts: nextHist,
      });
    })
    .end();

const run = (): string => {
  const seed0: U32 = 123456789;
  const batches = 3;
  const bf = batches.toFloat();
  const res = runBatches(0, batches, {
    state: seed0,
    mcCallSum: 0.0,
    bsCallSum: 0.0,
    mcPutSum: 0.0,
    bsPutSum: 0.0,
    int3dSum: 0.0,
    meanSum: 0.0,
    varSum: 0.0,
    skewSum: 0.0,
    kurtSum: 0.0,
    minVal: 0.0,
    maxVal: 0.0,
    wMeanSum: 0.0,
    cumMidSum: 0.0,
    cumEndSum: 0.0,
    medianSum: 0.0,
    q95Sum: 0.0,
    histCounts: filled(16, 0),
  });
  const histText = join(res.histCounts.map((c) => c.show()), ",");
  const histSum = res.histCounts.sum();
  return `mc_call=${(res.mcCallSum / bf).toFixed(6)} bs_call=${(res.bsCallSum / bf).toFixed(6)} mc_put=${(res.mcPutSum / bf).toFixed(6)} bs_put=${(res.bsPutSum / bf).toFixed(6)} int3d=${(res.int3dSum / bf).toFixed(6)} mean=${(res.meanSum / bf).toFixed(6)} var=${(res.varSum / bf).toFixed(6)} skew=${(res.skewSum / bf).toFixed(6)} kurt=${(res.kurtSum / bf).toFixed(6)} min=${res.minVal.toFixed(6)} max=${res.maxVal.toFixed(6)} wmean=${(res.wMeanSum / bf).toFixed(6)} cum_mid=${res.cumMidSum.toFixed(6)} cum_end=${res.cumEndSum.toFixed(6)} median=${(res.medianSum / bf).toFixed(6)} q95=${(res.q95Sum / bf).toFixed(6)} hsum=${histSum.show()} hist=${histText}`;
};

export const main: Main = run();
