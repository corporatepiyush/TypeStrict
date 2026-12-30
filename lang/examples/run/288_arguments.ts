export const main: Main = Do(function* () {
  const words = yield* programArguments();
  yield* print("got", words.len(), join(words, ","));
  return unit;
});
