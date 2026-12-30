const f0 = (a0: Int, a1: Int, a2: Int): Int => (5 - (a1 - a2 * (5 + (-1))) * ((5 + 6 - a1) - a2));
const f1 = (a0: Int, a1: Int, a2: Int): Int => (-2) - 9 - a0 - 9 + a2 - a0 + 5 + a0 + ((-4) - 3) + (a0 - a1) * a0;
const f2 = (a0: Int, a1: Int, a2: Int): Int => a2;
const f3 = (a0: Int, a1: Int, a2: Int): Int => 9 + ((a1 * a0) + (a0 + a0)) - a2;
export const main: Main = Do(function* () {
  yield* print(f0(-19, 8, -8));
  yield* print(f1(-19, 8, -8));
  yield* print(f2(-19, 8, -8));
  return yield* print(f3(-19, 8, -8));
});
