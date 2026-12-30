export const main: Main = Do(function* () {
  yield* print(show(filled(1, 7)));
  yield* print(show(filled(1, "x")));
  yield* print(show(filled(1, list(1))));
  yield* print(show(generate(1, (i) => i * i)));
  yield* print(show(generate(1, (i) => `#${i}`)));
  yield* print(filled(1, 2).sum());
  return yield* print(filled(1, 1.5) === generate(1, (i) => 1.5));
});
