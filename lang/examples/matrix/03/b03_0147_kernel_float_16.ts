export const main: Main = Do(function* () {
const xs = list<number>(372.75, 42.5, 328.875, -247.0, -163.375, 283.25, -346.25, -480.625, 151.5, -487.375, 169.0, 217.125, -409.375, -11.125, 100.25, 489.75);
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
