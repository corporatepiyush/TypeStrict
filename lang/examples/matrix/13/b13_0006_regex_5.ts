const re = regex("(?<n>-?\\d+)");
export const main: Main = Do(function* () {
  yield* print(show(re.parse("0")));
  yield* print(show(re.find("0")));
  yield* print(show(re.parse("-7")));
  yield* print(show(re.find("-7")));
  yield* print(show(re.parse("--7")));
  yield* print(show(re.find("--7")));
  yield* print(show(re.parse("x-12y34")));
  yield* print(show(re.find("x-12y34")));
  yield* print(show(re.parse("9223372036854775807")));
  yield* print(show(re.find("9223372036854775807")));
  yield* print(show(re.parse("9223372036854775808")));
  yield* print(show(re.find("9223372036854775808")));
  yield* print(show(re.parse("-9223372036854775808")));
  return yield* print(show(re.find("-9223372036854775808")));
});
