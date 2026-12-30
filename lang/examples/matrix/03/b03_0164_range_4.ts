export const main: Main = Do(function* () {
  yield* print(show(range(10, 15)));
  yield* print(range(10, 15).len());
  yield* print(show(range(10, 15).reverse()));
  yield* print(show(range(10, 15).map((x) => x % 10)));
  yield* print(show(range(10, 15).get(1)));
  yield* print(show(range(10, 15).last()));
  yield* print(range(10, 15).sum());
  return yield* print(range(10, 15).fold(0, (t, x) => t * 3 + x));
});
