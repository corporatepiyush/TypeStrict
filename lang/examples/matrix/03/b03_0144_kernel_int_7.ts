export const main: Main = Do(function* () {
const xs = list<Int>(681, -295, 687, 347, -663, 348, 246);
  yield* print(xs.sum());
  yield* print(show(xs.minimum()));
  yield* print(show(xs.maximum()));
  yield* print(show(xs.sorted()));
  yield* print(show(xs.sorted().reverse()));
  yield* print(show(xs.runningSum()));
  yield* print(show(xs.unique()));
  return yield* print(show(xs));
});
