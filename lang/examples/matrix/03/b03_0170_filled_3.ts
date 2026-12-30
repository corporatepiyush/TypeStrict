export const main: Main = Do(function* () {
  yield* print(show(filled(3, 7)));
  yield* print(show(filled(3, "x")));
  yield* print(show(filled(3, list(1))));
  yield* print(show(generate(3, (i) => i * i)));
  yield* print(show(generate(3, (i) => `#${i}`)));
  yield* print(filled(3, 2).sum());
  return yield* print(filled(3, 1.5) === generate(3, (i) => 1.5));
});
