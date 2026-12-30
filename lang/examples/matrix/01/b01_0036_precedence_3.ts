const f0 = (a0: Int, a1: Int, a2: Int): Int => ((1 - a2) + ((-8) - ((1 + 3) - a0 * a1)));
const f1 = (a0: Int, a1: Int, a2: Int): Int => (-4) + (((-4) + (-7) - a2) - ((4 - (-8)) + (-7)));
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((-5) - ((-1) - a0) + (-3)) * (a0 * (-8) - (a2 + 2)) - 5;
const f3 = (a0: Int, a1: Int, a2: Int): Int => a0 + (((-5) + a2) * 1 + 1 - a2);
export const main: Main = Do(function* () {
  yield* print(f0(13, -6, 7));
  yield* print(f1(13, -6, 7));
  yield* print(f2(13, -6, 7));
  return yield* print(f3(13, -6, 7));
});
