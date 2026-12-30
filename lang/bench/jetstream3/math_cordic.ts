// Fixed-point CORDIC trigonometry (JetStream 3.0 / SunSpider math-cordic).
const agConst = 0.6072529350;
const fixed = (x: number): number => x * 65536.0;
const toFloat = (x: number): number => x / 65536.0;

const angles: List<number> = list(
  fixed(45.0), fixed(26.565), fixed(14.0362), fixed(7.12502),
  fixed(3.57633), fixed(1.78991), fixed(0.895174), fixed(0.447614),
  fixed(0.223811), fixed(0.111906), fixed(0.055953), fixed(0.027977),
);

const asr = (v: number, shift: Int): number =>
  v.toInt().orElse(0).toI32Wrapping().shiftRight(shift).widen().toFloat();

const cordicStep = (
  x: number,
  y: number,
  targetAngle: number,
  currAngle: number,
  step: Int,
): number =>
  step >= 12
    ? toFloat(x) * toFloat(y)
    : targetAngle > currAngle
      ? cordicStep(
          x - asr(y, step),
          asr(x, step) + y,
          targetAngle,
          currAngle + angles.at(step),
          step + 1,
        )
      : cordicStep(
          x + asr(y, step),
          0.0 - asr(x, step) + y,
          targetAngle,
          currAngle - angles.at(step),
          step + 1,
        );

const cordicsincos = (target: number): number =>
  cordicStep(fixed(agConst), 0.0, fixed(target), 0.0, 0);

const runBatch = (i: Int, runs: Int, target: number, total: number): number =>
  i >= runs ? total : runBatch(i + 1, runs, target, total + cordicsincos(target));

const runRounds = (r: Int, rounds: Int, acc: number): number =>
  r >= rounds ? acc : runRounds(r + 1, rounds, acc + runBatch(0, 25000, 28.027, 0.0));

const single = runBatch(0, 25000, 28.027, 0.0);
const total = runRounds(0, 80, 0.0);
export const main: Main = `${single.toFixed(9)} ${total.toFixed(6)}`;
