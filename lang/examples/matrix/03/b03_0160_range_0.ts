export const main: Main = Do(function* () {
  yield* print(show(range(0, 0)));
  yield* print(range(0, 0).len());
  yield* print(show(range(0, 0).reverse()));
  yield* print(show(range(0, 0).map((x) => x % 10)));
  yield* print(show(range(0, 0).get(1)));
  yield* print(show(range(0, 0).last()));
  yield* print(range(0, 0).sum());
  return yield* print(range(0, 0).fold(0, (t, x) => t * 3 + x));
});
