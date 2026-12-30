const x: number = 1000000000000000.5;
export const main: Main = Do(function* () {
  yield* print(x.abs());
  yield* print(x.floor());
  yield* print(x.ceil());
  yield* print(x.trunc());
  yield* print(x.round());
  yield* print(x.abs().sqrt());
  yield* print(x.min(1.5));
  yield* print(x.max(1.5));
  yield* print(x.toInt().orElse(-1));
  yield* print(x.toFixed(3));
  return yield* print(x.toFixed(0));
});
