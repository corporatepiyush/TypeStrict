export const main: Main = Do(function* () {
const xs = list<Int>(653, -252, -454, -800, 152, -450, -768, 992, 953, -88, 732, 837, 642, -855, 457, 254);
  yield* print(xs.sum());
  yield* print(show(xs.minimum()));
  yield* print(show(xs.maximum()));
  yield* print(show(xs.sorted()));
  yield* print(show(xs.sorted().reverse()));
  yield* print(show(xs.runningSum()));
  yield* print(show(xs.unique()));
  return yield* print(show(xs));
});
