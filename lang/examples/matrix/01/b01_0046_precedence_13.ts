const f0 = (a0: Int, a1: Int, a2: Int): Int => ((1 - 3 * a1 + a1 + (-4)) + 6);
const f1 = (a0: Int, a1: Int, a2: Int): Int => a1;
const f2 = (a0: Int, a1: Int, a2: Int): Int => a0 - (-3);
const f3 = (a0: Int, a1: Int, a2: Int): Int => (((-4) - a1) + (-1) + 2 + 1 + 8);
export const main: Main = Do(function* () {
  yield* print(f0(15, -14, -13));
  yield* print(f1(15, -14, -13));
  yield* print(f2(15, -14, -13));
  return yield* print(f3(15, -14, -13));
});
