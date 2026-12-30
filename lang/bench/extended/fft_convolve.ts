// Iterative Cooley-Tukey Radix-2 FFT + Inverse FFT + Signal Convolution
// Flat List<number> real/imag buffers, N = 8192 repeated 8 times across harmonic signals,
// bit-reversal permutation, cos/sin twiddle factors, spectral peak magnitude, Parseval energy
// identity, and exact circular convolution check using zipWith/sum/maximum compute kernels.

const n = 8192;
const logN = 13;
const twoPi = 6.283185307179586;

const reverseBits = (x: Int, bit: Int, acc: Int): Int =>
  bit >= logN ? acc : reverseBits(x.shiftRight(1), bit + 1, acc.shiftLeft(1).or(x.and(1)));

const bitRevTable: List<Int> = range(0, n).map((i) => reverseBits(i, 0, 0));

type ComplexBuf = { readonly re: List<number>; readonly im: List<number> };

const bitRevLoop = (re: List<number>, im: List<number>, i: Int): ComplexBuf =>
  match(i >= n)
    .case(true, () => ({ re, im }))
    .case(false, () => {
      const j = bitRevTable.at(i);
      return match(i < j)
        .case(true, () => {
          const r1 = re.at(i);
          const r2 = re.at(j);
          const m1 = im.at(i);
          const m2 = im.at(j);
          return bitRevLoop(re.set(i, r2).set(j, r1), im.set(i, m2).set(j, m1), i + 1);
        })
        .case(false, () => bitRevLoop(re, im, i + 1))
        .end();
    })
    .end();

const butterflyBlocks = (
  re: List<number>,
  im: List<number>,
  base: Int,
  step: Int,
  half: Int,
  j: Int,
  wRe: number,
  wIm: number,
): ComplexBuf =>
  match(base >= n)
    .case(true, () => ({ re, im }))
    .case(false, () => {
      const uIdx = base + j;
      const vIdx = uIdx + half;
      const uRe = re.at(uIdx);
      const uIm = im.at(uIdx);
      const vRe = re.at(vIdx);
      const vIm = im.at(vIdx);
      const tRe = vRe * wRe - vIm * wIm;
      const tIm = vRe * wIm + vIm * wRe;
      return butterflyBlocks(
        re.set(uIdx, uRe + tRe).set(vIdx, uRe - tRe),
        im.set(uIdx, uIm + tIm).set(vIdx, uIm - tIm),
        base + step,
        step,
        half,
        j,
        wRe,
        wIm,
      );
    })
    .end();

const stageTwiddles = (
  re: List<number>,
  im: List<number>,
  half: Int,
  step: Int,
  ang: number,
  j: Int,
): ComplexBuf =>
  match(j >= half)
    .case(true, () => ({ re, im }))
    .case(false, () => {
      const theta = ang * j.toFloat();
      const next = butterflyBlocks(re, im, 0, step, half, j, theta.cos(), theta.sin());
      return stageTwiddles(next.re, next.im, half, step, ang, j + 1);
    })
    .end();

const stageLoop = (re: List<number>, im: List<number>, half: Int, sign: number): ComplexBuf =>
  match(half >= n)
    .case(true, () => ({ re, im }))
    .case(false, () => {
      const step = half * 2;
      const ang = sign * twoPi / step.toFloat();
      const next = stageTwiddles(re, im, half, step, ang, 0);
      return stageLoop(next.re, next.im, step, sign);
    })
    .end();

const fft = (re: List<number>, im: List<number>, invert: boolean): ComplexBuf => {
  const perm = bitRevLoop(re, im, 0);
  const sign = invert ? 1.0 : -1.0;
  const out = stageLoop(perm.re, perm.im, 1, sign);
  const invN = 1.0 / n.toFloat();
  return invert
    ? { re: out.re.map((v) => v * invN), im: out.im.map((v) => v * invN) }
    : out;
};

// Direct circular convolution with M-tap FIR kernel for exact verification
const firTaps = 32;

const directConvAt = (sig: List<number>, ker: List<number>, idx: Int, m: Int, acc: number): number =>
  match(m >= firTaps)
    .case(true, () => acc)
    .case(false, () => {
      const sIdx = idx >= m ? idx - m : idx - m + n;
      return directConvAt(sig, ker, idx, m + 1, acc + ker.at(m) * sig.at(sIdx));
    })
    .end();

type FilterAcc = { readonly convMaxErr: number; readonly convEnergySum: number };

const runFilterBank = (
  sig: List<number>,
  spec: ComplexBuf,
  round: Int,
  ch: Int,
  channels: Int,
  acc: FilterAcc,
): FilterAcc =>
  match(ch >= channels)
    .case(true, () => acc)
    .case(false, () => {
      const rf = round.toFloat();
      const cf = ch.toFloat();
      const ker = range(0, n).map((k) =>
        k < firTaps
          ? (1.0 / (k + 1).toFloat()) * ((0.2 + 0.07 * cf) * k.toFloat() + 0.1 * rf).cos()
          : 0.0,
      );
      const kerSpec = fft(ker.map((v) => v), filled(8192, 0.0), false);
      const prodRe = spec.re.zipWith(kerSpec.re, (a, b) => a * b)
        .zipWith(spec.im.zipWith(kerSpec.im, (a, b) => a * b), (p, q) => p - q);
      const prodIm = spec.re.zipWith(kerSpec.im, (a, b) => a * b)
        .zipWith(spec.im.zipWith(kerSpec.re, (a, b) => a * b), (p, q) => p + q);
      const conv = fft(prodRe.map((v) => v), prodIm.map((v) => v), true);
      const direct = range(0, n).map((idx) => directConvAt(sig, ker, idx, 0, 0.0));
      const convErr = conv.re.zipWith(direct, (a, b) => (a - b).abs()).maximum().orElse(0.0);
      const convEnergy = conv.re.zipWith(conv.re, (a, b) => a * b).sum();
      return runFilterBank(sig, spec, round, ch + 1, channels, {
        convMaxErr: acc.convMaxErr.max(convErr),
        convEnergySum: acc.convEnergySum + convEnergy,
      });
    })
    .end();

type FftStats = {
  readonly peakSum: number;
  readonly timeEnergySum: number;
  readonly freqEnergySum: number;
  readonly parsevalMaxErr: number;
  readonly roundtripMaxErr: number;
  readonly convMaxErr: number;
  readonly convEnergySum: number;
  readonly autoCorrLag0Sum: number;
};

const runRounds = (round: Int, total: Int, acc: FftStats): FftStats =>
  match(round >= total)
    .case(true, () => acc)
    .case(false, () => {
      const rf = round.toFloat();
      const f1 = (5 + round * 7).toFloat();
      const f2 = (31 + round * 11).toFloat();
      const f3 = (127 + round * 19).toFloat();
      const f4 = (509 + round * 23).toFloat();
      const invN = 1.0 / n.toFloat();

      const sig = range(0, n).map((k) => {
        const t = twoPi * k.toFloat() * invN;
        return (f1 * t).sin()
          + 0.6 * (f2 * t + 0.3 * rf).cos()
          + 0.35 * (f3 * t - 0.2 * rf).sin()
          + 0.15 * (f4 * t + 0.1 * rf).cos();
      });

      // Forward FFT of signal (passing fresh buffers for linear in-place mutation)
      const spec = fft(sig.map((v) => v), filled(8192, 0.0), false);

      // Spectral peak magnitude via zipWith + maximum
      const mags = spec.re.zipWith(spec.im, (a, b) => (a * a + b * b).sqrt());
      const peak = mags.maximum().orElse(0.0);

      // Parseval identity: sum |x_n|^2 == (1/N) * sum |X_k|^2
      const timeEnergy = sig.zipWith(sig, (a, b) => a * b).sum();
      const powerSpec = spec.re.zipWith(spec.re, (a, b) => a * b)
        .zipWith(spec.im.zipWith(spec.im, (a, b) => a * b), (p, q) => p + q);
      const freqEnergy = powerSpec.sum() * invN;
      const parsevalErr = (timeEnergy - freqEnergy).abs();

      // Inverse FFT roundtrip verification
      const back = fft(spec.re.map((v) => v), spec.im.map((v) => v), true);
      const rtErr = sig.zipWith(back.re, (a, b) => (a - b).abs()).maximum().orElse(0.0);

      // Autocorrelation via Wiener-Khinchin theorem: IFFT(|X|^2), lag-0 == timeEnergy
      const ac = fft(powerSpec.map((v) => v), filled(8192, 0.0), true);
      const lag0 = ac.re.at(0);

      // 7-channel FIR circular convolution bank via FFT + exact direct verification
      const fb = runFilterBank(sig, spec, round, 0, 7, { convMaxErr: 0.0, convEnergySum: 0.0 });

      return runRounds(round + 1, total, {
        peakSum: acc.peakSum + peak,
        timeEnergySum: acc.timeEnergySum + timeEnergy,
        freqEnergySum: acc.freqEnergySum + freqEnergy,
        parsevalMaxErr: acc.parsevalMaxErr.max(parsevalErr),
        roundtripMaxErr: acc.roundtripMaxErr.max(rtErr),
        convMaxErr: acc.convMaxErr.max(fb.convMaxErr),
        convEnergySum: acc.convEnergySum + fb.convEnergySum,
        autoCorrLag0Sum: acc.autoCorrLag0Sum + lag0,
      });
    })
    .end();

const res = runRounds(0, 8, {
  peakSum: 0.0,
  timeEnergySum: 0.0,
  freqEnergySum: 0.0,
  parsevalMaxErr: 0.0,
  roundtripMaxErr: 0.0,
  convMaxErr: 0.0,
  convEnergySum: 0.0,
  autoCorrLag0Sum: 0.0,
});

export const main: Main = print(
  `peak=${res.peakSum.toFixed(6)}`,
  `timeE=${res.timeEnergySum.toFixed(6)}`,
  `freqE=${res.freqEnergySum.toFixed(6)}`,
  `parsevalErr=${res.parsevalMaxErr.toFixed(6)}`,
  `rtErr=${res.roundtripMaxErr.toFixed(6)}`,
  `convErr=${res.convMaxErr.toFixed(6)}`,
  `convE=${res.convEnergySum.toFixed(6)}`,
  `ac0=${res.autoCorrLag0Sum.toFixed(6)}`,
);
