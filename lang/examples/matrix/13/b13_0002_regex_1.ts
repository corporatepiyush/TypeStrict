const re = regex("(?<w>[a-z]+)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("abc")));
  yield* print(show(re.find("abc")));
  yield* print(show(re.parse("Abc")));
  yield* print(show(re.find("Abc")));
  yield* print(show(re.parse("12 abc def")));
  yield* print(show(re.find("12 abc def")));
  yield* print(show(re.parse("")));
  yield* print(show(re.find("")));
  yield* print(show(re.parse("é")));
  yield* print(show(re.find("é")));
  yield* print(show(re.parse("a1")));
  return yield* print(show(re.find("a1")));
});
