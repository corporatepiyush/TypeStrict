const f0 = (a0: Int, a1: Int, a2: Int): Int => (a1 + 2) - ((-5) + a2) - (a1 + (a0 - (-9))) - (a0 - a1 + a1) - (-9);
const f1 = (a0: Int, a1: Int, a2: Int): Int => (((-3) * (-4) + a2) * ((a0 - (-2)) + 0 - a0) * (a1 - 0 + (9 - 5) + a2 * a1 - a2));
const f2 = (a0: Int, a1: Int, a2: Int): Int => (a1 - (a0 - a2) + a2 + (-2));
const f3 = (a0: Int, a1: Int, a2: Int): Int => (((a1 - a1) - a2 * 2) * (-5) + a1 - 1 - a2);
export const main: Main = Do(function* () {
  yield* print(f0(15, 7, -17));
  yield* print(f1(15, 7, -17));
  yield* print(f2(15, 7, -17));
  return yield* print(f3(15, 7, -17));
});
