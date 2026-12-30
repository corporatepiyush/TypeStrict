export const main: Main = Do(function* () {
  yield* print(show(filled(10, 7)));
  yield* print(show(filled(10, "x")));
  yield* print(show(filled(10, list(1))));
  yield* print(show(generate(10, (i) => i * i)));
  yield* print(show(generate(10, (i) => `#${i}`)));
  yield* print(filled(10, 2).sum());
  return yield* print(filled(10, 1.5) === generate(10, (i) => 1.5));
});
