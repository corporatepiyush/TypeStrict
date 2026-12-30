const f0 = (a0: Int, a1: Int, a2: Int): Int => ((a2 * a0 - a2) - ((-5) - a2 * a2) * (7 - 4 - (2 + a0) - 9 - (-2) - a0));
const f1 = (a0: Int, a1: Int, a2: Int): Int => (a1 * ((-7) + a1));
const f2 = (a0: Int, a1: Int, a2: Int): Int => (a2 + (a1 - 7 + (-5))) - a0 - 4 + (a0 + 7) - a2 - a0 * a2;
const f3 = (a0: Int, a1: Int, a2: Int): Int => a1 - (((a0 + a0) + a1 + a1) - (((-1) * a2) - ((-4) + 1)));
export const main: Main = Do(function* () {
  yield* print(f0(-3, 3, -7));
  yield* print(f1(-3, 3, -7));
  yield* print(f2(-3, 3, -7));
  return yield* print(f3(-3, 3, -7));
});
