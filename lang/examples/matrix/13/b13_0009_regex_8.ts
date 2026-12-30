const re = regex("(?:ab)*(?<t>c?)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("")));
  yield* print(show(re.find("")));
  yield* print(show(re.parse("ababc")));
  yield* print(show(re.find("ababc")));
  yield* print(show(re.parse("abx")));
  yield* print(show(re.find("abx")));
  yield* print(show(re.parse("c")));
  return yield* print(show(re.find("c")));
});
