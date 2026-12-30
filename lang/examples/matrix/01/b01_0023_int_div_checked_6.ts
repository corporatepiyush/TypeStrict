const div = (a: Int, b: Int): Int => b.nonZero().map((n) => a / n).orElse(-999);
const rem = (a: Int, b: Int): Int => b.nonZero().map((n) => a % n).orElse(-999);
export const main: Main = Do(function* () {
  yield* print(div(-100, 7));
  yield* print(rem(-100, 7));
  yield* print(div(-100, 0));
  yield* print(rem(-100, 0));
  yield* print(div(7, 7));
  yield* print((-100) / 7);
  return yield* print((-100) % 7);
});
