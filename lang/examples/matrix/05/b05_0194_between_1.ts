export const main: Main = Do(function* () {
  yield* print(show(between<0, 0>(-1)));
  yield* print(between<0, 0>(-1).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<0, 0>(0)));
  yield* print(between<0, 0>(0).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<0, 0>(1)));
  return yield* print(between<0, 0>(1).map((n) => n * 2 + 1).orElse(-77));
});
