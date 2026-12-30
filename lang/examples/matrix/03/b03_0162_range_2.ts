export const main: Main = Do(function* () {
  yield* print(show(range(-3, 3)));
  yield* print(range(-3, 3).len());
  yield* print(show(range(-3, 3).reverse()));
  yield* print(show(range(-3, 3).map((x) => x % 10)));
  yield* print(show(range(-3, 3).get(1)));
  yield* print(show(range(-3, 3).last()));
  yield* print(range(-3, 3).sum());
  return yield* print(range(-3, 3).fold(0, (t, x) => t * 3 + x));
});
