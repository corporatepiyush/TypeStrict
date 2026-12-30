export const main: Main = Do(function* () {
  yield* print(show(range(5, 2)));
  yield* print(range(5, 2).len());
  yield* print(show(range(5, 2).reverse()));
  yield* print(show(range(5, 2).map((x) => x % 10)));
  yield* print(show(range(5, 2).get(1)));
  yield* print(show(range(5, 2).last()));
  yield* print(range(5, 2).sum());
  return yield* print(range(5, 2).fold(0, (t, x) => t * 3 + x));
});
