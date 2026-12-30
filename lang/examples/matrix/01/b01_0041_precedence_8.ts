const f0 = (a0: Int, a1: Int, a2: Int): Int => 7 - ((2 + (-6) * a1) + ((-8) - 3 + (-4)));
const f1 = (a0: Int, a1: Int, a2: Int): Int => a0 - (-6);
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((a0 + (a0 - a0)) + 7 + a2 - 0 * (-8)) - ((((-6) - a0) + (4 + 3)) + 6 + a1 + (a0 + a1));
const f3 = (a0: Int, a1: Int, a2: Int): Int => ((((4 - a0) + (-6) * (-4)) - ((3 + (-7)) * (-8) - 7)) - (((-9) - a2 - (a2 + 7)) + a2));
export const main: Main = Do(function* () {
  yield* print(f0(-16, 6, 3));
  yield* print(f1(-16, 6, 3));
  yield* print(f2(-16, 6, 3));
  return yield* print(f3(-16, 6, 3));
});
