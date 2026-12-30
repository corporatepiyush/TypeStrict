const f0 = (a0: Int, a1: Int, a2: Int): Int => a0 - 3;
const f1 = (a0: Int, a1: Int, a2: Int): Int => (a0 + (a1 + ((-5) - (-6))) - (-2) - ((-1) * (-7)) + 5 + 7 * (-1));
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((a2 + (a2 * (-2) + a0 + a1)) - ((-1) - ((-7) + a1) - 6));
const f3 = (a0: Int, a1: Int, a2: Int): Int => ((4 * (a0 - 5) * 5 - (-1)) - 7);
export const main: Main = Do(function* () {
  yield* print(f0(9, 20, -12));
  yield* print(f1(9, 20, -12));
  yield* print(f2(9, 20, -12));
  return yield* print(f3(9, 20, -12));
});
