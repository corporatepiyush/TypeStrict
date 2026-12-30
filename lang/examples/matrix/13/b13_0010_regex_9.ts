const re = regex("(?<u>[^,]*),(?<v>[^,]*)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("a,b")));
  yield* print(show(re.find("a,b")));
  yield* print(show(re.parse(",")));
  yield* print(show(re.find(",")));
  yield* print(show(re.parse("a,b,c")));
  yield* print(show(re.find("a,b,c")));
  yield* print(show(re.parse("ab")));
  yield* print(show(re.find("ab")));
  yield* print(show(re.parse("日本,語")));
  return yield* print(show(re.find("日本,語")));
});
