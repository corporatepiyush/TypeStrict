// Nine mathematical partial sum series (JetStream 3.0 / SunSpider math-partial-sums).
type Sums = {
  readonly a1: number;
  readonly a2: number;
  readonly a3: number;
  readonly a4: number;
  readonly a5: number;
  readonly a6: number;
  readonly a7: number;
  readonly a8: number;
  readonly a9: number;
};

const zeroSums: Sums = {
  a1: 0.0, a2: 0.0, a3: 0.0, a4: 0.0, a5: 0.0,
  a6: 0.0, a7: 0.0, a8: 0.0, a9: 0.0,
};

const addSums = (x: Sums, y: Sums): Sums => ({
  a1: x.a1 + y.a1,
  a2: x.a2 + y.a2,
  a3: x.a3 + y.a3,
  a4: x.a4 + y.a4,
  a5: x.a5 + y.a5,
  a6: x.a6 + y.a6,
  a7: x.a7 + y.a7,
  a8: x.a8 + y.a8,
  a9: x.a9 + y.a9,
});

const twoThirds = 2.0 / 3.0;

const partialLoop = (
  k: Int,
  n: Int,
  alt: number,
  a1: number,
  a2: number,
  a3: number,
  a4: number,
  a5: number,
  a6: number,
  a7: number,
  a8: number,
  a9: number,
): Sums => {
  const kf = k.toFloat();
  const k2 = kf * kf;
  const k3 = k2 * kf;
  const sk = kf.sin();
  const ck = kf.cos();
  const nextAlt = 0.0 - alt;
  return k > n
    ? { a1: a1, a2: a2, a3: a3, a4: a4, a5: a5, a6: a6, a7: a7, a8: a8, a9: a9 }
    : partialLoop(
        k + 1,
        n,
        nextAlt,
        a1 + twoThirds.pow(kf - 1.0),
        a2 + kf.pow(0.0 - 0.5),
        a3 + 1.0 / (kf * (kf + 1.0)),
        a4 + 1.0 / (k3 * sk * sk),
        a5 + 1.0 / (k3 * ck * ck),
        a6 + 1.0 / kf,
        a7 + 1.0 / k2,
        a8 + nextAlt / kf,
        a9 + nextAlt / (2.0 * kf - 1.0),
      );
};

const partial = (n: Int): Sums =>
  partialLoop(1, n, 0.0 - 1.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0);

const sweep = (i: Int, acc: Sums): Sums =>
  i > 16384 ? acc : sweep(i * 2, addSums(acc, partial(i)));

const rounds = (r: Int, limit: Int, acc: Sums): Sums =>
  r >= limit ? acc : rounds(r + 1, limit, addSums(acc, sweep(1024, zeroSums)));

const run = (): string => {
  const s = rounds(0, 30, zeroSums);
  const classic = s.a6 + s.a7 + s.a8 + s.a9;
  const trig = s.a1 + s.a2 + s.a3 + s.a4 + s.a5;
  return `${classic.toFixed(6)} ${trig.toFixed(6)} ${s.a1.toFixed(6)} ${s.a2.toFixed(6)} ${s.a3.toFixed(6)} ${s.a4.toFixed(6)} ${s.a5.toFixed(6)} ${s.a6.toFixed(6)} ${s.a7.toFixed(6)} ${s.a8.toFixed(6)} ${s.a9.toFixed(6)}`;
};

export const main: Main = run();
