const read = (s: string): Option<Int> => s.parseInt();
export const main: Main = Do(function* () {
  yield* print(show(read("")));
  yield* print(show(read("abc")));
  yield* print(show(read("1.5")));
  yield* print(show(read(" 3")));
  yield* print(read("").map((n) => n + 1).orElse(-1));
  yield* print(read("abc").map((n) => n + 1).orElse(-1));
  yield* print(read("1.5").map((n) => n + 1).orElse(-1));
  return yield* print(read(" 3").map((n) => n + 1).orElse(-1));
});
