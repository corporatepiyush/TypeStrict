export const main: Main = Do(function* () {
  yield* print(show(finite(1.5)));
  yield* print(show(finite(0.0 / 0.0)));
  yield* print(show(finite(1.0 / 0.0)));
  yield* print(show(finite(-1.0 / 0.0)));
  yield* print(show(finite(0.0)));
  yield* print(show(finite(-3.25)));
  return yield* print(finite(2.5).map((x) => x * 4.0).orElse(0.0));
});
