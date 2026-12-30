const re = regex("(?<a>\\d+)(\\.(?<b>\\d+))?");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("3")));
  yield* print(show(re.find("3")));
  yield* print(show(re.parse("3.14")));
  yield* print(show(re.find("3.14")));
  yield* print(show(re.parse(".5")));
  yield* print(show(re.find(".5")));
  yield* print(show(re.parse("3.")));
  yield* print(show(re.find("3.")));
  yield* print(show(re.parse("v1.2.3")));
  yield* print(show(re.find("v1.2.3")));
  yield* print(show(re.parse("99999999999999999999")));
  return yield* print(show(re.find("99999999999999999999")));
});
