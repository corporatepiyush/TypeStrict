const div = (a: Int, b: Int): Int => b.nonZero().map((n) => a / n).orElse(-999);
const rem = (a: Int, b: Int): Int => b.nonZero().map((n) => a % n).orElse(-999);
export const main: Main = Do(function* () {
  yield* print(div(-7, -2));
  yield* print(rem(-7, -2));
  yield* print(div(-7, 0));
  yield* print(rem(-7, 0));
  yield* print(div(-2, 7));
  yield* print((-7) / 7);
  return yield* print((-7) % 7);
});
