export const main: Main = Do(function* () {
  yield* print(show(filled(0, 7)));
  yield* print(show(filled(0, "x")));
  yield* print(show(filled(0, list(1))));
  yield* print(show(generate(0, (i) => i * i)));
  yield* print(show(generate(0, (i) => `#${i}`)));
  yield* print(filled(0, 2).sum());
  return yield* print(filled(0, 1.5) === generate(0, (i) => 1.5));
});
