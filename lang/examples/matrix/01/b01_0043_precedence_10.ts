const f0 = (a0: Int, a1: Int, a2: Int): Int => a0;
const f1 = (a0: Int, a1: Int, a2: Int): Int => ((a0 - 4 + (4 * (-9))) + (-9) + 5 + (-5) - (-5) - ((a0 + a1 - a0 * 5) + ((4 + a2) - a2)));
const f2 = (a0: Int, a1: Int, a2: Int): Int => (a0 - (((-2) + a2 + (-5) * (-7)) - ((-2) + (-7))));
const f3 = (a0: Int, a1: Int, a2: Int): Int => ((a0 - ((-4) - a1) + a2 + (-3) * (6 - a2)) - (-6));
export const main: Main = Do(function* () {
  yield* print(f0(10, 8, -13));
  yield* print(f1(10, 8, -13));
  yield* print(f2(10, 8, -13));
  return yield* print(f3(10, 8, -13));
});
