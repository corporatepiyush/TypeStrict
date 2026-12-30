const re = regex("(?<k>\\w+)=(?<v>\\w*)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("a=1")));
  yield* print(show(re.find("a=1")));
  yield* print(show(re.parse("a=")));
  yield* print(show(re.find("a=")));
  yield* print(show(re.parse("=1")));
  yield* print(show(re.find("=1")));
  yield* print(show(re.parse("key=value;x=y")));
  yield* print(show(re.find("key=value;x=y")));
  yield* print(show(re.parse("nothing")));
  return yield* print(show(re.find("nothing")));
});
