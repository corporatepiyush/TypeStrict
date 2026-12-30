const div = (a: Int, b: Int): Int => b.nonZero().map((n) => a / n).orElse(-999);
const rem = (a: Int, b: Int): Int => b.nonZero().map((n) => a % n).orElse(-999);
export const main: Main = Do(function* () {
  yield* print(div(-9223372036854775807, 3));
  yield* print(rem(-9223372036854775807, 3));
  yield* print(div(-9223372036854775807, 0));
  yield* print(rem(-9223372036854775807, 0));
  yield* print(div(3, 7));
  yield* print((-9223372036854775807) / 7);
  return yield* print((-9223372036854775807) % 7);
});
