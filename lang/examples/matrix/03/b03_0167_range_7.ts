export const main: Main = Do(function* () {
  yield* print(show(range(-9223372036854775808, -9223372036854775805)));
  yield* print(range(-9223372036854775808, -9223372036854775805).len());
  yield* print(show(range(-9223372036854775808, -9223372036854775805).reverse()));
  yield* print(show(range(-9223372036854775808, -9223372036854775805).map((x) => x % 10)));
  yield* print(show(range(-9223372036854775808, -9223372036854775805).get(1)));
  return yield* print(show(range(-9223372036854775808, -9223372036854775805).last()));
});
