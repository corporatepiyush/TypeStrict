export const main: Main = Do(function* () {
const xs = range(0, 3000000).map((i) => i % 1009 - 500);
  yield* print(xs.sum());
  yield* print(show(xs.minimum()));
  yield* print(show(xs.maximum()));
  yield* print(xs.len());
  yield* print(show(xs.sorted().take(5)));
  yield* print(show(xs.runningSum().last()));
  yield* print(xs.filter((x) => x > 0).map((x) => x * 3).sum());
  yield* print(xs.unique().len());
  yield* print(xs.zipWith(xs, (a, b) => a * b).sum());
  yield* print(xs.count((x) => x === 0));
  yield* print(xs.map((x) => x.toFloat()).sum());
  yield* print(show(xs.map((x) => x.toFloat()).mean()));
  return yield* print(xs.reverse().sorted() === xs.sorted());
});
