export const main: Main = Do(function* () {
  yield* print(show(range(0, 1)));
  yield* print(range(0, 1).len());
  yield* print(show(range(0, 1).reverse()));
  yield* print(show(range(0, 1).map((x) => x % 10)));
  yield* print(show(range(0, 1).get(1)));
  yield* print(show(range(0, 1).last()));
  yield* print(range(0, 1).sum());
  return yield* print(range(0, 1).fold(0, (t, x) => t * 3 + x));
});
