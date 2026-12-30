const read = (s: string): Option<Int> => s.parseInt();
export const main: Main = Do(function* () {
  yield* print(show(read("1234567890123")));
  yield* print(show(read("9223372036854775807")));
  yield* print(show(read("-9223372036854775808")));
  yield* print(show(read("9223372036854775808")));
  yield* print(read("1234567890123").map((n) => n + 1).orElse(-1));
  yield* print(read("-9223372036854775808").map((n) => n + 1).orElse(-1));
  return yield* print(read("9223372036854775808").map((n) => n + 1).orElse(-1));
});
