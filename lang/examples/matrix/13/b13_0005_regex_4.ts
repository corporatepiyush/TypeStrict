const re = regex("(?<x>a+)|(?<y>b+)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("aaa")));
  yield* print(show(re.find("aaa")));
  yield* print(show(re.parse("b")));
  yield* print(show(re.find("b")));
  yield* print(show(re.parse("ab")));
  yield* print(show(re.find("ab")));
  yield* print(show(re.parse("")));
  yield* print(show(re.find("")));
  yield* print(show(re.parse("ccbbaacc")));
  return yield* print(show(re.find("ccbbaacc")));
});
