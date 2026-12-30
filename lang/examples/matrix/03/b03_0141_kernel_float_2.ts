export const main: Main = Do(function* () {
const xs = list<number>(19.625, -196.125);
  yield* print(xs.sum());
  yield* print(show(xs.minimum()));
  yield* print(show(xs.maximum()));
  yield* print(show(xs.sorted()));
  yield* print(show(xs.sorted().reverse()));
  yield* print(show(xs.runningSum()));
  yield* print(show(xs.unique()));
  yield* print(show(xs));
  return yield* print(show(xs.mean()));
});
