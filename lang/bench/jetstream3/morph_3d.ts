// 3D Mesh Sine-Wave Vertex Morphing (JetStream 3 / bomb-subtests 3d-morph):
// Morphs the Y coordinate of a 120x120x3 float vertex mesh across 15 phase steps
// and verifies the diagonal sine-cancellation invariant and coordinate checksum.

const loops = 15;
const nx = 120;
const nz = 120;
const meshSize: Natural = 43200;
const pi = 3.141592653589793;
const pi2nx = pi * 8.0 / 120.0;

const morphRow = (a: List<number>, i: Int, j: Int, negF30: number): List<number> => {
  const idx = 3 * (i * nx + j) + 1;
  const val = ((j - 1).toFloat() * pi2nx).sin() * negF30;
  return j >= nx ? a : morphRow(a.set(idx, val), i, j + 1, negF30);
};

const morphGrid = (a: List<number>, i: Int, negF30: number): List<number> =>
  i >= nz ? a : morphGrid(morphRow(a, i, 0, negF30), i + 1, negF30);

const morphSteps = (a: List<number>, step: Int): List<number> => {
  const f = step.toFloat() / loops.toFloat();
  const f30 = 0.0 - 50.0 * (f * pi * 2.0).sin();
  return step >= loops ? a : morphSteps(morphGrid(a, 0, 0.0 - f30), step + 1);
};

type Check = { diagSum: number; absSum: number };
const diagonalCheck = (a: List<number>, i: Int, acc: Check): Check => {
  const v = a.at(3 * (i * nx + i) + 1);
  return i >= nx
    ? acc
    : diagonalCheck(a, i + 1, { diagSum: acc.diagSum + v, absSum: acc.absSum + v.abs() });
};

type RoundAcc = { passed: Int; absTotal: number; sample: number };
const runRounds = (rounds: Int, acc: RoundAcc): RoundAcc => {
  const morphed = morphSteps(filled(meshSize, 0.0), 0);
  const chk = diagonalCheck(morphed, 0, { diagSum: 0.0, absSum: 0.0 });
  const passedInc = chk.diagSum.abs() < 1e-13 ? 1 : 0;
  const sample = morphed.at(3 * (5 * nx + 7) + 1);
  return rounds <= 0
    ? acc
    : runRounds(rounds - 1, {
        passed: acc.passed + passedInc,
        absTotal: acc.absTotal + chk.absSum,
        sample: sample,
      });
};

const run = (): string => {
  const res = runRounds(40, { passed: 0, absTotal: 0.0, sample: 0.0 });
  return `${res.passed.show()} ${res.absTotal.toFixed(6)} ${res.sample.toFixed(6)}`;
};

export const main: Main = run();
