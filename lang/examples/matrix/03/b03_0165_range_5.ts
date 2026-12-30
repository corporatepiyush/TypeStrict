export const main: Main = Do(function* () {
  yield* print(show(range(-10, -10)));
  yield* print(range(-10, -10).len());
  yield* print(show(range(-10, -10).reverse()));
  yield* print(show(range(-10, -10).map((x) => x % 10)));
  yield* print(show(range(-10, -10).get(1)));
  yield* print(show(range(-10, -10).last()));
  yield* print(range(-10, -10).sum());
  return yield* print(range(-10, -10).fold(0, (t, x) => t * 3 + x));
});
