const f0 = (a0: Int, a1: Int, a2: Int): Int => (((-8) + a1 + 1) + a0 + (-3) + a2) + (a0 * 8 + 5 * a1 - a1 * ((-4) - 1));
const f1 = (a0: Int, a1: Int, a2: Int): Int => ((a1 + a1 * 5 * (-3)) - a2);
const f2 = (a0: Int, a1: Int, a2: Int): Int => (((0 - a0 - a2) + a0) - ((a1 - (-8)) - (a2 * 6) + ((a0 * a2) * (a1 + 4))));
const f3 = (a0: Int, a1: Int, a2: Int): Int => a0 - 3;
export const main: Main = Do(function* () {
  yield* print(f0(11, 13, 0));
  yield* print(f1(11, 13, 0));
  yield* print(f2(11, 13, 0));
  return yield* print(f3(11, 13, 0));
});
