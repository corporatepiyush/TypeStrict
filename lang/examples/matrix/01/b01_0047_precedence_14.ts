const f0 = (a0: Int, a1: Int, a2: Int): Int => a1;
const f1 = (a0: Int, a1: Int, a2: Int): Int => (-1) + (a1 - (9 + (-9))) - (a1 + a2) + ((-3) * 7);
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((((-8) - (-5)) + (5 + a2)) + a2 - a2 - (-1) * (-2));
const f3 = (a0: Int, a1: Int, a2: Int): Int => a1 * (a1 - (a1 - (-1) + a1 + a1));
export const main: Main = Do(function* () {
  yield* print(f0(-14, 5, 10));
  yield* print(f1(-14, 5, 10));
  yield* print(f2(-14, 5, 10));
  return yield* print(f3(-14, 5, 10));
});
