const re = regex("(?<h>[0-2]?\\d):(?<m>[0-5]\\d)(?<s>:[0-5]\\d)?");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("9:05")));
  yield* print(show(re.find("9:05")));
  yield* print(show(re.parse("23:59:59")));
  yield* print(show(re.find("23:59:59")));
  yield* print(show(re.parse("24:60")));
  yield* print(show(re.find("24:60")));
  yield* print(show(re.parse("at 7:30 pm")));
  return yield* print(show(re.find("at 7:30 pm")));
});
