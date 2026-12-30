const f0 = (a0: Int, a1: Int, a2: Int): Int => (a1 - a0 * a2 + a0 - 4 - ((a2 * a2) - 7));
const f1 = (a0: Int, a1: Int, a2: Int): Int => a2;
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((-5) * a1) + (-1) * a1 * 8 * 4 - a1 * a1 - a1;
const f3 = (a0: Int, a1: Int, a2: Int): Int => ((a2 - 8 - (4 - 6) - a0) - ((a2 * 8 + (2 - 3)) - 7));
export const main: Main = Do(function* () {
  yield* print(f0(-4, -18, 15));
  yield* print(f1(-4, -18, 15));
  yield* print(f2(-4, -18, 15));
  return yield* print(f3(-4, -18, 15));
});
