const re = regex("(?<first>.)(?<rest>.*)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("")));
  yield* print(show(re.find("")));
  yield* print(show(re.parse("é")));
  yield* print(show(re.find("é")));
  yield* print(show(re.parse("é😀日")));
  yield* print(show(re.find("é😀日")));
  yield* print(show(re.parse("line\nbreak")));
  return yield* print(show(re.find("line\nbreak")));
});
