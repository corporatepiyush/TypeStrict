export const main: Main = Do(function* () {
  yield* print(show(between<0, 10>(-1)));
  yield* print(between<0, 10>(-1).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<0, 10>(0)));
  yield* print(between<0, 10>(0).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<0, 10>(5)));
  yield* print(between<0, 10>(5).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<0, 10>(10)));
  yield* print(between<0, 10>(10).map((n) => n * 2 + 1).orElse(-77));
  yield* print(show(between<0, 10>(11)));
  return yield* print(between<0, 10>(11).map((n) => n * 2 + 1).orElse(-77));
});
