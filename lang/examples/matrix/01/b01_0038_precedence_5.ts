const f0 = (a0: Int, a1: Int, a2: Int): Int => a0;
const f1 = (a0: Int, a1: Int, a2: Int): Int => a0;
const f2 = (a0: Int, a1: Int, a2: Int): Int => a2;
const f3 = (a0: Int, a1: Int, a2: Int): Int => a2 + (a2 + (-7)) - a0 - 8 - 4 * a0 + ((a2 - 6 * a1) * 2 + (a0 + a0));
export const main: Main = Do(function* () {
  yield* print(f0(19, 13, 5));
  yield* print(f1(19, 13, 5));
  yield* print(f2(19, 13, 5));
  return yield* print(f3(19, 13, 5));
});
