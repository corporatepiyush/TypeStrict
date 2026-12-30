const f0 = (a0: Int, a1: Int, a2: Int): Int => (a0 + ((a0 + a2) - ((-2) * a0)) + 1);
const f1 = (a0: Int, a1: Int, a2: Int): Int => (a1 + a0);
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((-7) + a1 * a0 - a2) * ((5 - (-5) + a0) + a0);
const f3 = (a0: Int, a1: Int, a2: Int): Int => ((-1) + (((-6) + a1 * ((-9) + 5)) * (9 - a0) + (3 + (-2))));
export const main: Main = Do(function* () {
  yield* print(f0(17, -8, 14));
  yield* print(f1(17, -8, 14));
  yield* print(f2(17, -8, 14));
  return yield* print(f3(17, -8, 14));
});
