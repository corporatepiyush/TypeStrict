const div = (a: Int, b: Int): Int => b.nonZero().map((n) => a / n).orElse(-999);
const rem = (a: Int, b: Int): Int => b.nonZero().map((n) => a % n).orElse(-999);
export const main: Main = Do(function* () {
  yield* print(div(-5, 8));
  yield* print(rem(-5, 8));
  yield* print(div(-5, 0));
  yield* print(rem(-5, 0));
  yield* print(div(8, 7));
  yield* print((-5) / 7);
  return yield* print((-5) % 7);
});
