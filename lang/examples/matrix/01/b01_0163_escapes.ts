export const main: Main = Do(function* () {
  yield* print("a\tb\nc");
  yield* print(show("\u00e9\x41\0"));
  yield* print('single \'q\' \"d\"');
  yield* print("\u{1F600}".length());
  return yield* print("\\");
});
