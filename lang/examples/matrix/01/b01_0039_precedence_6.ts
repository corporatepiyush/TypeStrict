const f0 = (a0: Int, a1: Int, a2: Int): Int => a0 - 2 - (a2 + 9) + 6 + 0 + 9 - a1 - a2;
const f1 = (a0: Int, a1: Int, a2: Int): Int => (a1 + ((a0 - (4 - 3)) - (4 - a2 + a0 + 7)));
const f2 = (a0: Int, a1: Int, a2: Int): Int => ((((-6) - a1 + (-7)) * a1 - (a1 + a2)) - a0 + ((8 * 2) + a2 + a2));
const f3 = (a0: Int, a1: Int, a2: Int): Int => a0 - 0;
export const main: Main = Do(function* () {
  yield* print(f0(11, 18, 16));
  yield* print(f1(11, 18, 16));
  yield* print(f2(11, 18, 16));
  return yield* print(f3(11, 18, 16));
});
