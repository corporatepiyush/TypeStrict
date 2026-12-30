export const main: Main = Do(function* () {
  yield* print(show(range(9223372036854775804, 9223372036854775807)));
  yield* print(range(9223372036854775804, 9223372036854775807).len());
  yield* print(show(range(9223372036854775804, 9223372036854775807).reverse()));
  yield* print(show(range(9223372036854775804, 9223372036854775807).map((x) => x % 10)));
  yield* print(show(range(9223372036854775804, 9223372036854775807).get(1)));
  return yield* print(show(range(9223372036854775804, 9223372036854775807).last()));
});
