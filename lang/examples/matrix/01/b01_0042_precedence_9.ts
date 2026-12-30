const f0 = (a0: Int, a1: Int, a2: Int): Int => (((a0 - 1 + 9) - a1) - a1);
const f1 = (a0: Int, a1: Int, a2: Int): Int => a0;
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((((a0 * a2) + a2) + ((a0 - a2) - a1)) + (-2) * (-2) - 8 + (a0 - a1));
const f3 = (a0: Int, a1: Int, a2: Int): Int => ((a2 - a1) - (a1 + a1)) * a0 - (a1 + a2 * 8) + (-4);
export const main: Main = Do(function* () {
  yield* print(f0(1, -2, -13));
  yield* print(f1(1, -2, -13));
  yield* print(f2(1, -2, -13));
  return yield* print(f3(1, -2, -13));
});
