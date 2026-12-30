const div = (a: Int, b: Int): Int => b.nonZero().map((n) => a / n).orElse(-999);
const rem = (a: Int, b: Int): Int => b.nonZero().map((n) => a % n).orElse(-999);
export const main: Main = Do(function* () {
  yield* print(div(-4611686018427387904, -5));
  yield* print(rem(-4611686018427387904, -5));
  yield* print(div(-4611686018427387904, 0));
  yield* print(rem(-4611686018427387904, 0));
  yield* print(div(-5, 7));
  yield* print((-4611686018427387904) / 7);
  return yield* print((-4611686018427387904) % 7);
});
