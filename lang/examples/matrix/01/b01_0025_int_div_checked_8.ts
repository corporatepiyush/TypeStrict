const div = (a: Int, b: Int): Int => b.nonZero().map((n) => a / n).orElse(-999);
const rem = (a: Int, b: Int): Int => b.nonZero().map((n) => a % n).orElse(-999);
export const main: Main = Do(function* () {
  yield* print(div(123456789, 1000));
  yield* print(rem(123456789, 1000));
  yield* print(div(123456789, 0));
  yield* print(rem(123456789, 0));
  yield* print(div(1000, 7));
  yield* print((123456789) / 7);
  return yield* print((123456789) % 7);
});
