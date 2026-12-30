export const main: Main = Do(function* () {
  yield* print(show(between<1, 1>(0)));
  yield* print(between<1, 1>(0).map((n) => n * 2 + 1).orElse(-77));
  yield* print(between<1, 1>(0).map((n) => 1000 / n).orElse(-77));
  yield* print(between<1, 1>(0).map((n) => 1000 % n).orElse(-77));
  yield* print(show(between<1, 1>(1)));
  yield* print(between<1, 1>(1).map((n) => n * 2 + 1).orElse(-77));
  yield* print(between<1, 1>(1).map((n) => 1000 / n).orElse(-77));
  yield* print(between<1, 1>(1).map((n) => 1000 % n).orElse(-77));
  yield* print(show(between<1, 1>(2)));
  yield* print(between<1, 1>(2).map((n) => n * 2 + 1).orElse(-77));
  yield* print(between<1, 1>(2).map((n) => 1000 / n).orElse(-77));
  return yield* print(between<1, 1>(2).map((n) => 1000 % n).orElse(-77));
});
